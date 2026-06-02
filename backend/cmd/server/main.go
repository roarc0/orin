package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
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

	if cfg.AuthMode == "dev" {
		log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339})
	} else {
		zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	}
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	ctx := context.Background()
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
	noteSvc := notes.NewService(q)
	reviewSvc := reviews.NewService(q)
	transferSvc := transfers.NewService(q)

	staticFS := frontend.FS()

	mux := api.NewMux(userSvc, deckSvc, noteSvc, reviewSvc, transferSvc, staticFS)
	handler := auth.Middleware(auth.Config{
		Mode:       cfg.AuthMode,
		DevSubject: cfg.DevAuthSubject,
		DevEmail:   cfg.DevAuthEmail,
		DevDisplay: cfg.DevAuthDisplay,
	})(mux)

	addr := ":" + cfg.Port
	log.Info().Str("addr", addr).Str("auth_mode", cfg.AuthMode).Msg("server starting")
	if err := http.ListenAndServe(addr, h2c.NewHandler(handler, &http2.Server{})); err != nil {
		log.Fatal().Err(err).Msg("server error")
	}
}
