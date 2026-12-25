package auth

import (
	"database/sql"
	"encoding/json"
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
	defer conn.Exec("DELETE FROM users WHERE external_subject IN ($1, $2)", "google:"+sub, "google:"+sub+"b")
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
			id, name := sub, "Ana"
			if r.Header.Get("Authorization") == "Bearer second" {
				id, name = sub+"b", "Bea"
			}
			fmt.Fprintf(w, `{"sub":%q,"email":"test@example.test","email_verified":%t,"name":%q,"picture":"https://lh3.example/a.png"}`, id, r.Header.Get("Authorization") != "Bearer unverified", name)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	defer fake.Close()
	g.oauth.Endpoint.TokenURL = fake.URL + "/token"
	g.userinfo = fake.URL + "/profile"
	app := g.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p, ok := PrincipalFromContext(r.Context())
		if !ok || p.Subject != "google:"+sub || p.DisplayName != "Ana" || p.Picture != "https://lh3.example/a.png" {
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
		if state == "" || challenge == "" || dest.Query().Get("redirect_uri") != origin+"/auth/callback" || dest.Query().Get("prompt") != "consent select_account" || dest.Query().Get("access_type") != "offline" {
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

func TestGoogleAccounts(t *testing.T) {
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
	defer conn.Exec("DELETE FROM users WHERE external_subject LIKE $1", "google:"+sub+"%")
	photo := "http://insecure.example/a.png"
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/token" {
			code := r.FormValue("code")
			if r.FormValue("grant_type") == "refresh_token" {
				code = strings.TrimPrefix(r.FormValue("refresh_token"), "refresh-")
				if code == "bea" {
					w.WriteHeader(400)
					fmt.Fprint(w, `{"error":"invalid_grant"}`)
					return
				}
			}
			fmt.Fprintf(w, `{"access_token":%q,"refresh_token":"refresh-%s","token_type":"Bearer","expires_in":3600}`, code, code)
			return
		}
		code := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		fmt.Fprintf(w, `{"sub":%q,"email":"%s@example.test","email_verified":true,"name":%q,"picture":%q}`, sub+code, code, code, photo)
	}))
	defer fake.Close()
	g.oauth.Endpoint.TokenURL = fake.URL + "/token"
	g.userinfo = fake.URL + "/profile"
	var seen Principal
	app := g.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { seen, _ = PrincipalFromContext(r.Context()) }))
	var session *http.Cookie
	do := func(method, path, account string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, origin+path, nil)
		if session != nil {
			req.AddCookie(session)
		}
		req.Header.Set("X-Orin-Account", account)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		for _, c := range rec.Result().Cookies() {
			if c.Name == "__Host-orin_session" {
				session = c
			}
		}
		return rec
	}
	type entry struct {
		ID, Email, Name, Picture string
		Active                   bool
	}
	list := func() []entry {
		var out []entry
		if err := json.NewDecoder(do("GET", "/auth/sessions", "").Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	login := func(code string) {
		res := do("GET", "/auth/login/google", "").Result()
		dest, _ := url.Parse(res.Header.Get("Location"))
		req := httptest.NewRequest("GET", origin+"/auth/callback?state="+dest.Query().Get("state")+"&code="+code, nil)
		req.AddCookie(res.Cookies()[0])
		if session != nil {
			req.AddCookie(session)
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Header().Get("Location") != "/decks" {
			t.Fatal("login failed", code)
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == "__Host-orin_session" {
				session = c
			}
		}
	}
	login("ana")
	login("bea")
	login("ana")
	got := list()
	if len(got) != 2 || got[0].Name != "ana" || !got[0].Active || got[1].Name != "bea" || got[1].Active || got[0].Picture != "" {
		t.Fatalf("unexpected accounts %+v", got)
	}
	ana, bea := got[0].ID, got[1].ID
	var sealed []byte
	if conn.QueryRow("SELECT google_refresh FROM users WHERE public_id=$1", ana).Scan(&sealed); strings.Contains(string(sealed), "refresh-ana") {
		t.Fatal("refresh token stored in plain text")
	}
	// The picture refreshes once a day when the profile is fetched, and a revoked grant is forgotten.
	photo = "https://lh3.example/new.png"
	const profile = "/user.v1.UserService/GetCurrentUser"
	picture := func(id string) (pic string, revoked bool) {
		conn.QueryRow("SELECT picture, google_refresh IS NULL FROM users WHERE public_id=$1", id).Scan(&pic, &revoked)
		return
	}
	do("POST", profile, ana)
	if pic, _ := picture(ana); pic != "" {
		t.Fatal("refreshed before a day passed")
	}
	conn.Exec("UPDATE users SET picture_checked_at = NOW() - INTERVAL '2 days' WHERE external_subject LIKE $1", "google:"+sub+"%")
	do("POST", profile, ana)
	if pic, _ := picture(ana); pic != photo {
		t.Fatal("picture not refreshed", pic)
	}
	do("POST", "/auth/switch?account="+bea, "")
	do("POST", profile, bea)
	if pic, revoked := picture(bea); pic != "" || !revoked {
		t.Fatal("revoked grant kept", pic, revoked)
	}
	do("POST", "/auth/switch?account="+ana, "")
	if do("POST", "/auth/switch?account=missing", "").Code != 404 || do("POST", "/auth/switch?account="+bea, "").Code != 204 {
		t.Fatal("switch failed")
	}
	if do("POST", "/deck.v1.DeckService/ListDecks", bea).Code != 200 || seen.DisplayName != "bea" {
		t.Fatal("switched account not active", seen)
	}
	if do("POST", "/deck.v1.DeckService/ListDecks", ana).Code != 401 {
		t.Fatal("stale tab accepted")
	}
	if do("POST", "/auth/logout?account="+ana, "").Code != 204 {
		t.Fatal("logout of other account failed")
	}
	if got = list(); len(got) != 1 || got[0].ID != bea || !got[0].Active {
		t.Fatalf("unexpected accounts after logout %+v", got)
	}
	for i := range maxAccounts + 1 {
		login(fmt.Sprint("x", i))
	}
	if got = list(); len(got) != maxAccounts || got[0].Name != fmt.Sprint("x", maxAccounts) {
		t.Fatalf("account limit not applied %+v", got)
	}
	if do("POST", "/auth/logout", "").Code != 204 || len(list()) != maxAccounts-1 {
		t.Fatal("logout of active account failed")
	}
}
