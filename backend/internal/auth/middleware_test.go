package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/roarc/orin/backend/internal/auth"
)

func TestDevAgentRequiresLocalPeer(t *testing.T) {
	h := auth.Middleware(auth.Config{Mode: "dev"})(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for peer, want := range map[string]int{"192.0.2.1:8000": 403, "[::1]:8000": 200, "127.0.0.1:8000": 200} {
		req := httptest.NewRequest(http.MethodPost, "/agent.v1.AgentService/ListJobs", nil)
		req.RemoteAddr = peer
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Errorf("%s returned %d", peer, rec.Code)
		}
	}
}

func TestDevMiddleware_InjectsFakePrincipal(t *testing.T) {
	cfg := auth.Config{
		Mode:       "dev",
		DevSubject: "test-subject",
		DevEmail:   "test@example.com",
		DevDisplay: "Test User",
	}
	var called bool
	handler := auth.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			t.Fatal("principal not in context")
		}
		if p.Subject != "test-subject" {
			t.Errorf("want subject %q, got %q", "test-subject", p.Subject)
		}
		if p.Email != "test@example.com" {
			t.Errorf("want email %q, got %q", "test@example.com", p.Email)
		}
		if p.DisplayName != "Test User" {
			t.Errorf("want display_name %q, got %q", "Test User", p.DisplayName)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Error("handler was not called")
	}
}

func TestJWTMiddleware_ExtractsHeaderPrincipal(t *testing.T) {
	cfg := auth.Config{Mode: "jwt"}
	var called bool
	handler := auth.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		p, ok := auth.PrincipalFromContext(r.Context())
		if !ok {
			t.Fatal("principal not in context")
		}
		if p.Subject != "sub-123" {
			t.Errorf("want subject %q, got %q", "sub-123", p.Subject)
		}
		if p.Email != "user@example.com" {
			t.Errorf("want email %q, got %q", "user@example.com", p.Email)
		}
		if p.DisplayName != "User Name" {
			t.Errorf("want display_name %q, got %q", "User Name", p.DisplayName)
		}
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Auth-Subject", "sub-123")
	req.Header.Set("X-Auth-Email", "user@example.com")
	req.Header.Set("X-Auth-Display-Name", "User Name")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	if !called {
		t.Error("handler was not called")
	}
}

func TestJWTMiddleware_RejectsRequestWithoutSubject(t *testing.T) {
	cfg := auth.Config{Mode: "jwt"}
	handler := auth.Middleware(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for unauthenticated request")
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", rec.Code)
	}
}
