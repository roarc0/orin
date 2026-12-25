package api

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/otelconnect"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/roarc/orin/api/go/agent/v1/agentv1connect"
	deckv1connect "github.com/roarc/orin/api/go/deck/v1/deckv1connect"
	notev1connect "github.com/roarc/orin/api/go/note/v1/notev1connect"
	reviewv1connect "github.com/roarc/orin/api/go/review/v1/reviewv1connect"
	transferv1connect "github.com/roarc/orin/api/go/transfer/v1/transferv1connect"
	userv1connect "github.com/roarc/orin/api/go/user/v1/userv1connect"
	"github.com/roarc/orin/backend/internal/agent"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
	"github.com/rs/zerolog/log"
)

func NewMux(
	userSvc *users.Service,
	deckSvc *decks.Service,
	noteSvc *notes.Service,
	reviewSvc *reviews.Service,
	transferSvc *transfers.Service,
	agentSvc *agent.Service,
	staticFiles fs.FS,
) http.Handler {
	mux := http.NewServeMux()
	otelInterceptor, _ := otelconnect.NewInterceptor()
	interceptors := connect.WithInterceptors(otelInterceptor, loggingInterceptor())

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`)) //nolint:errcheck
	})
	mux.Handle("/metrics", promhttp.Handler())

	mux.Handle(userv1connect.NewUserServiceHandler(&UserHandler{users: userSvc}, interceptors, connect.WithReadMaxBytes(2<<20)))
	mux.Handle(deckv1connect.NewDeckServiceHandler(&DeckHandler{decks: deckSvc, users: userSvc}, interceptors, connect.WithReadMaxBytes(2<<20)))
	mux.Handle(notev1connect.NewNoteServiceHandler(&NoteHandler{notes: noteSvc, users: userSvc}, interceptors, connect.WithReadMaxBytes(64<<20)))
	mux.Handle(reviewv1connect.NewReviewServiceHandler(&ReviewHandler{reviews: reviewSvc, users: userSvc}, interceptors, connect.WithReadMaxBytes(2<<20)))
	// Leave room for base64 expansion of a 128 MiB native backup over Connect JSON.
	mux.Handle(transferv1connect.NewTransferServiceHandler(&TransferHandler{transfers: transferSvc, users: userSvc}, interceptors, connect.WithReadMaxBytes(172<<20)))

	mux.Handle(agentv1connect.NewAgentServiceHandler(&AgentHandler{service: agentSvc, users: userSvc}, interceptors, connect.WithReadMaxBytes(2<<20)))

	if staticFiles != nil {
		mux.Handle("/", http.FileServerFS(staticFiles))
		// Serve the SPA shell on direct visits and reloads without masking missing assets.
		for _, route := range []string{"GET /decks", "GET /decks/{id}", "GET /review", "GET /offline", "GET /stats", "GET /browse", "GET /transfer", "GET /agent", "GET /login"} {
			mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
				http.ServeFileFS(w, r, staticFiles, "index.html")
			})
		}
	}

	return corsMiddleware(mux)
}

func corsMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if strings.HasPrefix(r.URL.Path, "/agent.v1.") {
				u, err := url.Parse(origin)
				if err != nil || (u.Host != r.Host && u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") {
					http.Error(w, "Origin not allowed", http.StatusForbidden)
					return
				}
			}
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Connect-Protocol-Version, Connect-Timeout-Ms, X-User-Subject, X-User-Email, X-User-Display-Name")
			w.Header().Set("Access-Control-Expose-Headers", "Connect-Content-Encoding, Grpc-Status, Grpc-Message")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func loggingInterceptor() connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			resp, err := next(ctx, req)
			dur := time.Since(start).Milliseconds()

			codeStr := "ok"
			ev := log.Info()
			if err != nil {
				codeStr = connect.CodeOf(err).String()
				ev = log.Error().Err(err)
			}

			ev.Str("proc", req.Spec().Procedure).
				Str("code", codeStr).
				Int64("ms", dur).
				Msg("rpc")
			return resp, err
		}
	}
}

func requirePrincipal(ctx context.Context) (auth.Principal, error) {
	p, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		return auth.Principal{}, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("no principal"))
	}
	return p, nil
}
