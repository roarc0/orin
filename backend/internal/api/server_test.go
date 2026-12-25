package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/roarc/orin/backend/internal/api"
)

func TestStudyRoutes(t *testing.T) {
	files := fstest.MapFS{
		"index.html":    {Data: []byte("app")},
		"_app/start.js": {Data: []byte("script")},
	}
	mux := api.NewMux(nil, nil, nil, nil, nil, nil, files)
	for path, body := range map[string]string{
		"/login?error=expired": "app",
		"/agent?job=abc":       "app",
		"/decks":               "app",
		"/decks/abc":           "app",
		"/review?deck=abc":     "app",
		"/_app/start.js":       "script",
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || rec.Body.String() != body {
			t.Errorf("%s returned %d %q", path, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_app/missing.js", nil))
	if rec.Code != 404 {
		t.Errorf("missing asset returned %d", rec.Code)
	}
}
