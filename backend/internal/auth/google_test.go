package auth

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"golang.org/x/oauth2"
)

func TestGoogleConfig(t *testing.T) {
	for _, origin := range []string{"", "http://example.test", "https://user@example.test", "https://example.test/path", "https://example.test?test"} {
		if _, err := NewGoogle(nil, origin, "id", "secret"); err == nil {
			t.Errorf("accepted %q", origin)
		}
	}
	if _, err := NewGoogle(nil, "http://localhost:5173", "id", ""); err == nil {
		t.Fatal("missing secret")
	}
}

func TestGoogleSession(t *testing.T) {
	database := os.Getenv("DATABASE_URL")
	if database == "" {
		t.Skip("DATABASE_URL not set")
	}
	conn, err := sql.Open("pgx", database)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	q := db.New(conn)
	const origin = "https://orin.example"
	g, err := NewGoogle(q, origin, "id", "secret")
	if err != nil {
		t.Fatal(err)
	}
	sub := xid.New().String()
	defer conn.Exec("DELETE FROM users WHERE external_subject=$1", "google:"+sub)
	var challenge string
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != challenge {
				t.Error("wrong verifier")
			}
			fmt.Fprintf(w, `{"access_token":%q,"token_type":"Bearer"}`, r.FormValue("code"))
		case "/profile":
			fmt.Fprintf(w, `{"sub":%q,"email":"test@example.test","email_verified":%t,"name":"Ana"}`, sub, r.Header.Get("Authorization") == "Bearer verified")
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer fake.Close()
	g.oauth.Endpoint.TokenURL = fake.URL + "/token"
	g.userinfo = fake.URL + "/profile"
	app := g.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFromContext(r.Context())
		if !ok || p.Subject != "google:"+sub || p.DisplayName != "Ana" {
			t.Fatal("incorrect principal", p)
		}
	}))
	request := func(method, path string, cookie *http.Cookie, account, source string) *http.Response {
		req := httptest.NewRequest(method, origin+path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		req.Header.Set("X-Orin-Account", account)
		req.Header.Set("X-Auth-Subject", "spoofed")
		req.Header.Set("Origin", source)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		return rec.Result()
	}
	login := func(code string) *http.Response {
		res := request("GET", "/auth/login/google", nil, "", "")
		dest, err := url.Parse(res.Header.Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		state := dest.Query().Get("state")
		challenge = dest.Query().Get("code_challenge")
		if state == "" || challenge == "" || dest.Query().Get("redirect_uri") != origin+"/auth/callback" || dest.Query().Get("prompt") != "select_account" {
			t.Fatal("incorrect login redirect")
		}
		flow := res.Cookies()[0]
		if got := request("GET", "/auth/callback?state=wrong&code=x", flow, "", "").Header.Get("Location"); got != "/login?error=expired" {
			t.Fatal("accepted invalid state")
		}
		return request("GET", "/auth/callback?state="+state+"&code="+code, flow, "", "")
	}
	if got := login("unverified").Header.Get("Location"); got != "/login?error=failed" {
		t.Fatal("accepted unverified address")
	}
	session := func() *http.Cookie {
		res := login("verified")
		if res.Header.Get("Location") != "/decks" {
			t.Fatal("login failed")
		}
		for _, c := range res.Cookies() {
			if c.Name == "__Host-orin_session" && c.Secure && c.HttpOnly && c.SameSite == http.SameSiteLaxMode && c.MaxAge > 0 && !strings.Contains(c.Value, sub) {
				return c
			}
		}
		t.Fatal("missing secure cookie")
		return nil
	}
	c := session()
	u, err := q.GetUserBySubject(t.Context(), "google:"+sub)
	if err != nil {
		t.Fatal(err)
	}
	const path = "/deck.v1.DeckService/ListDecks"
	for _, tc := range []struct {
		cookie           *http.Cookie
		id, origin, path string
		want             int
	}{
		{nil, u.PublicID, origin, path, 401},
		{c, "other", origin, path, 401},
		{c, u.PublicID, "https://other.example", path, 403},
		{c, u.PublicID, origin, path, 200},
		{c, u.PublicID, origin, "/auth/logout", 204},
		{c, u.PublicID, origin, path, 401},
	} {
		if got := request("POST", tc.path, tc.cookie, tc.id, tc.origin).StatusCode; got != tc.want {
			t.Fatalf("%s got %d want %d", tc.path, got, tc.want)
		}
	}
	c = session()
	if _, err := conn.Exec("UPDATE login_sessions SET expires_at=now() WHERE user_id=$1", u.ID); err != nil {
		t.Fatal(err)
	}
	if request("POST", path, c, u.PublicID, origin).StatusCode != 401 {
		t.Fatal("accepted expired session")
	}
}
