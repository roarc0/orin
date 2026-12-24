package reviews_test

import (
	"os"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/users"
	"github.com/rs/xid"
)

func TestMixedDueQueue(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	conn := stdlib.OpenDBFromPool(pool)
	defer conn.Close()
	q := dbsqlc.New(conn)
	editor := notes.NewService(conn)
	trainer := reviews.NewService(q)
	library := decks.NewService(q)
	newUser := func() int64 {
		t.Helper()
		id := xid.New().String()
		u, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: id, Email: id + "@example.com"})
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	owner, other := newUser(), newUser()
	defer conn.ExecContext(ctx, "DELETE FROM users WHERE id IN ($1, $2)", owner, other)
	addDeck := func(user int64, name string) string {
		t.Helper()
		d, err := library.CreateDeck(ctx, user, name, "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := editor.CreateNote(ctx, user, d.PublicID, "cloze0000000000000000001", map[string]string{
			"text": "{{c1::One}} {{c2::Two}}",
		}); err != nil {
			t.Fatal(err)
		}
		return d.PublicID
	}
	first := addDeck(owner, "First")
	second := addDeck(owner, "Second")
	addDeck(other, "Private")
	queue, err := trainer.GetCards(ctx, owner, "", 1, 10, 0)
	if err != nil || len(queue) != 4 {
		t.Fatalf("want 4 due cards, got %d, %v", len(queue), err)
	}
	for i, card := range queue {
		if card.DeckPublicID != first && card.DeckPublicID != second {
			t.Fatal("returned another user's card")
		}
		if i == 1 && card.NotePublicID == queue[0].NotePublicID {
			t.Fatal("adjacent cloze siblings despite an available second deck")
		}
	}
	if _, err := trainer.SubmitReview(ctx, owner, queue[0].PublicID, reviews.RatingGood); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "UPDATE cards SET repetitions=1 WHERE public_id=$1", queue[3].PublicID); err != nil {
		t.Fatal(err)
	}
	remaining, err := trainer.GetCards(ctx, owner, "", 1, 10, 0)
	if err != nil || len(remaining) != 3 || remaining[0].PublicID != queue[3].PublicID {
		t.Fatalf("expected the previously studied card first among 3 remaining, got %v, %v", remaining, err)
	}
}
