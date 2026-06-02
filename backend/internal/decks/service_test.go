package decks_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/users"
)

func TestCreateDeck(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := dbsqlc.New(stdlib.OpenDBFromPool(pool))
	userSvc := users.NewService(q)
	p := auth.Principal{Subject: "deck-test-user-1", Email: "d@d.com", DisplayName: "Deck User"}
	u, err := userSvc.ProvisionUser(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}

	svc := decks.NewService(q)
	deck, err := svc.CreateDeck(context.Background(), u.ID, "My Deck", "test deck")
	if err != nil {
		t.Fatal(err)
	}
	if deck.Name != "My Deck" {
		t.Errorf("want %q got %q", "My Deck", deck.Name)
	}
}
