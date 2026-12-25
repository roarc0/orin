package decks_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	pb "github.com/roarc/orin/api/go/deck/v1"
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
	deck, err := svc.CreateDeck(context.Background(), u.ID, "My Deck", "test deck", "", "")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	defer svc.DeleteDeck(ctx, u.ID, deck.PublicID)
	change := &pb.TopicChange{Id: deck.PublicID, After: "History, Science"}
	if err = svc.SetTopics(ctx, u.ID, []*pb.TopicChange{change, {Id: "foreign", After: "Private"}}); err == nil {
		t.Fatal("partial bulk change")
	}
	if err = svc.SetTopics(ctx, u.ID, []*pb.TopicChange{change}); err != nil {
		t.Fatal(err)
	}
	if err = svc.SetTopics(ctx, u.ID, []*pb.TopicChange{change}); err == nil {
		t.Fatal("stale edit")
	}
	if err = svc.Trash(ctx, -1, deck.PublicID, true); err == nil {
		t.Fatal("foreign deletion")
	}
	if err = svc.Trash(ctx, u.ID, deck.PublicID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.GetDeck(ctx, u.ID, deck.PublicID); err == nil {
		t.Fatal("deck still visible")
	}
	if err = svc.Trash(ctx, -1, deck.PublicID, false); err == nil {
		t.Fatal("foreign restore")
	}
	if err = svc.Trash(ctx, u.ID, deck.PublicID, false); err != nil {
		t.Fatal(err)
	}
	if got, e := svc.GetDeck(ctx, u.ID, deck.PublicID); e != nil || got.Topics != change.After {
		t.Fatal(got, e)
	}
	if deck.Name != "My Deck" {
		t.Errorf("want %q got %q", "My Deck", deck.Name)
	}
}

func TestValidAppearance(t *testing.T) {
	cases := []struct {
		color, icon string
		want        bool
	}{
		{"", "", true},
		{"accent", "languages", true},
		{"#ff0000", "", false},
		{"", "../../etc", false},
		{"Primary", "", false},
	}
	for _, c := range cases {
		if got := decks.ValidAppearance(c.color, c.icon); got != c.want {
			t.Errorf("ValidAppearance(%q, %q) = %v, want %v", c.color, c.icon, got, c.want)
		}
	}
}

func TestUpdateDeckAppearance(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := dbsqlc.New(stdlib.OpenDBFromPool(pool))
	u, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: "deck-test-appearance", Email: "a@d.com"})
	if err != nil {
		t.Fatal(err)
	}
	svc := decks.NewService(q)
	deck, err := svc.CreateDeck(ctx, u.ID, "Colors", "", "accent", "brain")
	if err != nil {
		t.Fatal(err)
	}
	defer svc.DeleteDeck(ctx, u.ID, deck.PublicID)

	// Renaming without appearance fields keeps color and icon.
	renamed, err := svc.UpdateDeck(ctx, u.ID, deck.PublicID, "Renamed", "", decks.Appearance{})
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "Renamed" || renamed.Color != "accent" || renamed.Icon != "brain" {
		t.Errorf("rename changed appearance: %+v", renamed)
	}

	empty := ""
	reset, err := svc.UpdateDeck(ctx, u.ID, deck.PublicID, "Renamed", "", decks.Appearance{Color: &empty, Icon: &empty})
	if err != nil {
		t.Fatal(err)
	}
	if reset.Color != "" || reset.Icon != "" {
		t.Errorf("want reset appearance, got %q/%q", reset.Color, reset.Icon)
	}

	bad := "#fff"
	if _, err := svc.UpdateDeck(ctx, u.ID, deck.PublicID, "Renamed", "", decks.Appearance{Color: &bad}); !errors.Is(err, decks.ErrInvalidAppearance) {
		t.Errorf("want ErrInvalidAppearance, got %v", err)
	}
}
