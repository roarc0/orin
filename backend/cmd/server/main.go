package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"github.com/roarc/orin/backend/internal/api"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/config"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/frontend"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx := context.Background()
	// Connect via pgxpool for health check / ping
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	migrationsDir := "migrations"
	if err := db.Migrate(cfg.DatabaseURL, migrationsDir); err != nil {
		slog.Error("migration failed", "err", err)
		os.Exit(1)
	}

	// Wrap the pool in a stdlib-compatible *sql.DB so sqlc queries satisfy database/sql DBTX interface.
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	q := dbsqlc.New(sqlDB)
	userSvc := users.NewService(q)
	deckSvc := decks.NewService(q)
	noteSvc := notes.NewService(q)
	reviewSvc := reviews.NewService(q)
	transferSvc := transfers.NewService(q)

	// frontend.FS() returns the embedded static assets from internal/frontend/build/.
	// In the Docker build the directory is replaced with the compiled SvelteKit output.
	staticFS := frontend.FS()

	mux := api.NewMux(userSvc, deckSvc, noteSvc, reviewSvc, transferSvc, staticFS)
	handler := auth.Middleware(auth.Config{
		Mode:       cfg.AuthMode,
		DevSubject: cfg.DevAuthSubject,
		DevEmail:   cfg.DevAuthEmail,
		DevDisplay: cfg.DevAuthDisplay,
	})(mux)

	addr := ":" + cfg.Port
	slog.Info("server starting", "addr", addr, "auth_mode", cfg.AuthMode)
	if err := http.ListenAndServe(addr, h2c.NewHandler(handler, &http2.Server{})); err != nil {
		slog.Error("server error", "err", err)
		os.Exit(1)
	}
}
