package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	userrpc "github.com/roarc/orin/api/go/user/v1/userv1connect"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

type Google struct {
	q                        *db.Queries
	oauth                    oauth2.Config
	origin, userinfo, prefix string
	// seal encrypts stored refresh tokens with a key derived from the client secret.
	seal cipher.AEAD
}

func NewGoogle(q *db.Queries, origin, id, secret string) (*Google, error) {
	origin = strings.TrimSuffix(origin, "/")
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.User != nil || origin != u.Scheme+"://"+u.Host ||
		(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()))) {
		return nil, errors.New("set ORIN_PUBLIC_URL to the HTTPS origin or loopback HTTP origin used by the browser")
	}
	if id == "" || secret == "" {
		return nil, errors.New("Google sign-in requires GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET")
	}
	g := &Google{q: q, origin: origin, userinfo: "https://openidconnect.googleapis.com/v1/userinfo", oauth: oauth2.Config{
		ClientID: id, ClientSecret: secret, Endpoint: endpoints.Google, RedirectURL: origin + "/auth/callback",
		Scopes: []string{"openid", "email", "profile"},
	}}
	if u.Scheme == "https" {
		g.prefix = "__Host-"
	}
	key := sha256.Sum256([]byte("orin google refresh token\x00" + secret))
	block, _ := aes.NewCipher(key[:])
	g.seal, _ = cipher.NewGCM(block)
	return g, nil
}

func (g *Google) cookie(w http.ResponseWriter, name, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: g.prefix + "orin_" + name, Value: value, Path: "/", MaxAge: seconds, HttpOnly: true, Secure: g.prefix != "", SameSite: http.SameSiteLaxMode})
}

func (g *Google) login(w http.ResponseWriter, r *http.Request) {
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	g.cookie(w, "flow", state+"."+verifier, 600)
	// Consent makes Google return a refresh token on every sign-in, which keeps the profile picture current.
	http.Redirect(w, r, g.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.AccessTypeOffline,
		oauth2.SetAuthURLParam("prompt", "consent select_account")), http.StatusFound)
}

func (g *Google) identify(ctx context.Context, code, verifier string) (Principal, string, error) {
	token, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Principal{}, "", err
	}
	p, err := g.profile(ctx, g.oauth.TokenSource(ctx, token))
	return p, token.RefreshToken, err
}

func (g *Google) profile(ctx context.Context, tokens oauth2.TokenSource) (Principal, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.userinfo, nil)
	if err != nil {
		return Principal{}, err
	}
	res, err := oauth2.NewClient(ctx, tokens).Do(req)
	if err != nil {
		return Principal{}, err
	}
	defer res.Body.Close()
	var info struct {
		Sub, Email, Name, Picture string
		Verified                  bool `json:"email_verified"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&info) != nil || info.Sub == "" || info.Email == "" || !info.Verified {
		return Principal{}, errors.New("unverified Google profile")
	}
	if !strings.HasPrefix(info.Picture, "https://") {
		info.Picture = ""
	}
	return Principal{Mode: "google", Subject: "google:" + info.Sub, Email: info.Email, DisplayName: info.Name, Picture: info.Picture}, nil
}

// maxAccounts bounds how many Google accounts one browser keeps signed in.
const maxAccounts = 5

func (g *Google) encrypt(token string) []byte {
	if token == "" {
		return nil
	}
	nonce := make([]byte, g.seal.NonceSize())
	rand.Read(nonce)
	return g.seal.Seal(nonce, nonce, []byte(token), nil)
}

func (g *Google) decrypt(sealed []byte) (string, error) {
	n := g.seal.NonceSize()
	if len(sealed) < n {
		return "", errors.New("short refresh token")
	}
	token, err := g.seal.Open(nil, sealed[:n], sealed[n:], nil)
	return string(token), err
}

// refreshPicture updates the stored Google picture at most once a day per account.
func (g *Google) refreshPicture(ctx context.Context, subject string) {
	sealed, err := g.q.ClaimPictureRefresh(ctx, subject)
	if err != nil {
		return
	}
	token, err := g.decrypt(sealed)
	if err != nil {
		g.q.ForgetGoogleRefresh(ctx, subject)
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	p, err := g.profile(ctx, g.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: token}))
	var revoked *oauth2.RetrieveError
	if errors.As(err, &revoked) && revoked.ErrorCode == "invalid_grant" {
		g.q.ForgetGoogleRefresh(ctx, subject)
		return
	}
	if err == nil && p.Subject == subject {
		g.q.SavePicture(ctx, db.SavePictureParams{ExternalSubject: subject, Picture: p.Picture})
	}
}

func digest(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

// tokens returns the browser's session tokens; the first one is the active account.
func (g *Google) tokens(r *http.Request) []string {
	cookie, err := r.Cookie(g.prefix + "orin_session")
	if err != nil {
		return nil
	}
	var tokens []string
	for _, t := range strings.Split(cookie.Value, ".") {
		if t != "" && len(tokens) < maxAccounts {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

func (g *Google) hash(r *http.Request) []byte {
	if tokens := g.tokens(r); len(tokens) > 0 {
		return digest(tokens[0])
	}
	return nil
}

func (g *Google) save(w http.ResponseWriter, tokens []string) {
	if len(tokens) == 0 {
		g.cookie(w, "session", "", -1)
		return
	}
	g.cookie(w, "session", strings.Join(tokens, "."), 30*24*60*60)
}

type account struct {
	token string
	user  db.User
}

// accounts resolves the browser's tokens, dropping expired or revoked sessions.
func (g *Google) accounts(ctx context.Context, r *http.Request) ([]account, error) {
	var list []account
	for _, t := range g.tokens(r) {
		u, err := g.q.SessionUser(ctx, digest(t))
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, err
		}
		list = append(list, account{t, u})
	}
	return list, nil
}

func tokensOf(list []account) []string {
	tokens := make([]string, len(list))
	for i, a := range list {
		tokens[i] = a.token
	}
	return tokens
}

// find returns the index of the account with the given public ID, or the active one when id is empty.
func find(list []account, id string) int {
	for i, a := range list {
		if id == "" || a.user.PublicID == id {
			return i
		}
	}
	return -1
}

func (g *Google) sessions(w http.ResponseWriter, r *http.Request) {
	list, err := g.accounts(r.Context(), r)
	if err != nil {
		http.Error(w, "Session unavailable", 503)
		return
	}
	type entry struct {
		ID      string `json:"id"`
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
		Active  bool   `json:"active"`
	}
	out := []entry{}
	for i, a := range list {
		out = append(out, entry{a.user.PublicID, a.user.Email, a.user.DisplayName, a.user.Picture, i == 0})
	}
	g.save(w, tokensOf(list))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (g *Google) switchAccount(w http.ResponseWriter, r *http.Request) {
	list, err := g.accounts(r.Context(), r)
	if err != nil {
		http.Error(w, "Session unavailable", 503)
		return
	}
	i := find(list, r.URL.Query().Get("account"))
	if r.URL.Query().Get("account") == "" || i < 0 {
		http.Error(w, "Account not signed in", 404)
		return
	}
	g.save(w, append([]string{list[i].token}, tokensOf(append(list[:i:i], list[i+1:]...))...))
	w.WriteHeader(http.StatusNoContent)
}

func (g *Google) logout(w http.ResponseWriter, r *http.Request) {
	list, err := g.accounts(r.Context(), r)
	if err != nil {
		http.Error(w, "Unable to sign out", 503)
		return
	}
	i := find(list, r.URL.Query().Get("account"))
	if i < 0 {
		http.Error(w, "Session expired", 401)
		return
	}
	if g.q.EndSession(r.Context(), digest(list[i].token)) != nil {
		http.Error(w, "Unable to sign out", 503)
		return
	}
	g.save(w, tokensOf(append(list[:i:i], list[i+1:]...)))
	g.cookie(w, "flow", "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func (g *Google) callback(w http.ResponseWriter, r *http.Request) {
	fail := func(reason string) { http.Redirect(w, r, "/login?error="+reason, http.StatusSeeOther) }
	c, err := r.Cookie(g.prefix + "orin_flow")
	if err != nil {
		fail("expired")
		return
	}
	state, verifier, ok := strings.Cut(c.Value, ".")
	query := r.URL.Query()
	if !ok || state == "" || state != query.Get("state") || verifier == "" {
		fail("expired")
		return
	}
	g.cookie(w, "flow", "", -1)
	if query.Get("error") == "access_denied" {
		fail("cancelled")
		return
	}
	if query.Get("code") == "" {
		fail("failed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	p, refresh, err := g.identify(ctx, query.Get("code"), verifier)
	if err != nil {
		fail("failed")
		return
	}
	list, err := g.accounts(ctx, r)
	token := rand.Text()
	if err != nil || g.q.StartSession(ctx, db.StartSessionParams{PublicID: xid.New().String(), ExternalSubject: p.Subject, Email: p.Email, DisplayName: p.DisplayName, Picture: p.Picture, TokenHash: digest(token), GoogleRefresh: g.encrypt(refresh)}) != nil {
		fail("failed")
		return
	}
	// Signing in again replaces that account's old session; the oldest accounts fall off past the limit.
	tokens := []string{token}
	for _, a := range list {
		if a.user.ExternalSubject == p.Subject || len(tokens) == maxAccounts {
			g.q.EndSession(ctx, digest(a.token))
			continue
		}
		tokens = append(tokens, a.token)
	}
	g.save(w, tokens)
	http.Redirect(w, r, "/decks", http.StatusSeeOther)
}

func (g *Google) Handler(app http.Handler) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /auth/login/google", g.login)
	routes.HandleFunc("GET /auth/callback", g.callback)
	routes.HandleFunc("GET /auth/sessions", g.sessions)
	routes.HandleFunc("POST /auth/switch", g.switchAccount)
	routes.HandleFunc("POST /auth/logout", g.logout)
	routes.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == "GET" || r.Method == "HEAD") && r.URL.Path != "/metrics" && !strings.Contains(r.URL.Path, ".v1.") {
			app.ServeHTTP(w, r)
			return
		}
		hash := g.hash(r)
		if hash == nil {
			http.Error(w, "Sign in required", 401)
			return
		}
		u, err := g.q.SessionUser(r.Context(), hash)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Session expired", 401)
			return
		}
		if err != nil {
			http.Error(w, "Session unavailable", 503)
			return
		}
		// A stale tab must never submit a previous account's edits under a new cookie.
		if r.URL.Path != userrpc.UserServiceGetCurrentUserProcedure && r.Header.Get("X-Orin-Account") != u.PublicID {
			http.Error(w, "Account changed", 401)
			return
		}
		if r.URL.Path == userrpc.UserServiceGetCurrentUserProcedure {
			g.refreshPicture(r.Context(), u.ExternalSubject)
		}
		p := Principal{Mode: "google", Subject: u.ExternalSubject, Email: u.Email, DisplayName: u.DisplayName, Picture: u.Picture}
		app.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		if !strings.HasPrefix(r.URL.Path, "/_app/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		if origin := r.Header.Get("Origin"); origin != "" && origin != g.origin {
			http.Error(w, "Unexpected origin", 403)
			return
		}
		routes.ServeHTTP(w, r)
	})
}
