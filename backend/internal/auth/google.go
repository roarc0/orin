package auth

import (
	"context"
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
	return g, nil
}

func (g *Google) cookie(w http.ResponseWriter, name, value string, seconds int) {
	http.SetCookie(w, &http.Cookie{Name: g.prefix + "orin_" + name, Value: value, Path: "/", MaxAge: seconds, HttpOnly: true, Secure: g.prefix != "", SameSite: http.SameSiteLaxMode})
}

func (g *Google) login(w http.ResponseWriter, r *http.Request) {
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	g.cookie(w, "flow", state+"."+verifier, 600)
	http.Redirect(w, r, g.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account")), http.StatusFound)
}

func (g *Google) identify(ctx context.Context, code, verifier string) (Principal, error) {
	token, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Principal{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.userinfo, nil)
	if err != nil {
		return Principal{}, err
	}
	res, err := g.oauth.Client(ctx, token).Do(req)
	if err != nil {
		return Principal{}, err
	}
	defer res.Body.Close()
	var info struct {
		Sub, Email, Name string
		Verified         bool `json:"email_verified"`
	}
	if res.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&info) != nil || info.Sub == "" || info.Email == "" || !info.Verified {
		return Principal{}, errors.New("unverified Google profile")
	}
	return Principal{Mode: "google", Subject: "google:" + info.Sub, Email: info.Email, DisplayName: info.Name}, nil
}

func (g *Google) hash(r *http.Request) []byte {
	cookie, err := r.Cookie(g.prefix + "orin_session")
	if err != nil {
		return nil
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	return hash[:]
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
	p, err := g.identify(ctx, query.Get("code"), verifier)
	if err != nil {
		fail("failed")
		return
	}
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	if g.q.EndSession(ctx, g.hash(r)) != nil || g.q.StartSession(ctx, db.StartSessionParams{PublicID: xid.New().String(), ExternalSubject: p.Subject, Email: p.Email, DisplayName: p.DisplayName, TokenHash: hash[:]}) != nil {
		fail("failed")
		return
	}
	g.cookie(w, "session", token, 30*24*60*60)
	http.Redirect(w, r, "/decks", http.StatusSeeOther)
}

func (g *Google) Handler(app http.Handler) http.Handler {
	routes := http.NewServeMux()
	routes.HandleFunc("GET /auth/login/google", g.login)
	routes.HandleFunc("GET /auth/callback", g.callback)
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
		if r.Method == http.MethodPost && r.URL.Path == "/auth/logout" {
			if g.q.EndSession(r.Context(), hash) != nil {
				http.Error(w, "Unable to sign out", 503)
				return
			}
			g.cookie(w, "session", "", -1)
			g.cookie(w, "flow", "", -1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		p := Principal{Mode: "google", Subject: u.ExternalSubject, Email: u.Email, DisplayName: u.DisplayName}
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
