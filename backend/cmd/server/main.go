package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/agent"
	"github.com/roarc/orin/backend/internal/api"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/config"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/frontend"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/telemetry"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	if cfg.AuthMode == "dev" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
	} else {
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	}
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTel, err := telemetry.Setup(ctx, "orin")
	if err != nil {
		log.Fatal().Err(err).Msg("telemetry setup failed")
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		shutdownTel(ctx)
	}()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("db connect failed")
	}
	defer pool.Close()

	if err := db.Migrate(cfg.DatabaseURL, "migrations"); err != nil {
		log.Fatal().Err(err).Msg("migration failed")
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	q := dbsqlc.New(sqlDB)
	userSvc := users.NewService(q)
	deckSvc := decks.NewService(q)
	noteSvc := notes.NewService(sqlDB)
	reviewSvc := reviews.NewService(q)
	transferSvc := transfers.NewService(sqlDB)

	autostart := os.Getenv("ORIN_AI_AUTOSTART") == "1"
	provider, err := agent.FromEnv(cfg.AuthMode == "dev" || autostart)
	if err != nil {
		log.Fatal().Err(err).Msg("invalid agent configuration")
	}
	if autostart {
		// Status reuses a running server and only starts one on a free port.
		m := provider.Status(ctx, true)
		event := log.Info()
		if m.Status != "ready" && m.Status != "starting" {
			event = log.Warn()
		}
		event.Str("status", m.Status).Str("model", m.Name).Str("endpoint", m.Endpoint).Msg("agent model")
	}
	agentSvc := agent.New(sqlDB, provider)
	go agentSvc.Run(ctx)

	staticFS := frontend.FS()

	mux := api.NewMux(userSvc, deckSvc, noteSvc, reviewSvc, transferSvc, agentSvc, staticFS)
	var handler http.Handler
	switch cfg.AuthMode {
	case "google":
		google, err := auth.NewGoogle(q, os.Getenv("ORIN_PUBLIC_URL"), os.Getenv("GOOGLE_CLIENT_ID"), os.Getenv("GOOGLE_CLIENT_SECRET"))
		if err != nil {
			log.Fatal().Err(err).Msg("invalid authentication configuration")
		}
		handler = google.Handler(mux)
	case "dev", "jwt", "proxy":
		handler = auth.Middleware(auth.Config{
			Mode:       cfg.AuthMode,
			DevSubject: cfg.DevAuthSubject,
			DevEmail:   cfg.DevAuthEmail,
			DevDisplay: cfg.DevAuthDisplay,
		})(mux)
	default:
		log.Fatal().Msg("unknown AUTH_MODE")
	}

	addr := ":" + cfg.Port
	log.Info().Str("addr", addr).Str("auth_mode", cfg.AuthMode).Msg("server starting")

	srv := &http.Server{
		Addr:    addr,
		Handler: h2c.NewHandler(handler, &http2.Server{}),
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutCtx); err != nil {
			log.Error().Err(err).Msg("graceful shutdown failed")
		}
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal().Err(err).Msg("server error")
	}
	log.Info().Msg("server stopped")
}
