package notes_test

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
)

func TestClozeStudy(t *testing.T) {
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
	u, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: "cloze-study-test", Email: "cloze-study@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	library := decks.NewService(q)
	deck, err := library.CreateDeck(ctx, u.ID, "Geography", "")
	if err != nil {
		t.Fatal(err)
	}
	defer library.DeleteDeck(ctx, u.ID, deck.PublicID)

	editor := notes.NewService(conn)
	const clozeID = "cloze0000000000000000001"
	for _, text := range []string{"No marker", "{{c1:: }}", "{{c1::Rome}} in {{c2::"} {
		if _, err := editor.CreateNote(ctx, u.ID, deck.PublicID, clozeID, map[string]string{"text": text}); err == nil {
			t.Fatalf("accepted malformed cloze %q", text)
		}
	}
	original := map[string]string{"text": "{{c1::Rome::city}} in {{c2::Italy}} ({{c1::Roma}})"}
	note, err := editor.CreateNote(ctx, u.ID, deck.PublicID, clozeID, original)
	if err != nil {
		t.Fatal(err)
	}
	checkDeck := func(due int32) {
		t.Helper()
		d, err := library.GetDeck(ctx, u.ID, deck.PublicID)
		if err != nil || d.CardCount != 2 || d.DueCount != due {
			t.Fatalf("expected 2 cards, %d due, got %+v, %v", due, d, err)
		}
	}
	checkDeck(2)
	cards, err := q.GetCardsByNoteID(ctx, note.ID)
	if err != nil || len(cards) != 2 {
		t.Fatalf("created cards %v, %v", cards, err)
	}
	trainer := reviews.NewService(q)
	for range 2 {
		if _, err = trainer.SubmitReview(ctx, u.ID, cards[1].PublicID, reviews.RatingGood); err != nil {
			t.Fatal(err)
		}
	}
	checkDeck(1)
	if _, err = editor.UpdateNote(ctx, u.ID, note.PublicID, map[string]string{"text": "{{c1::Rome}} in {{c3::Italy}}"}); err != nil {
		t.Fatal(err)
	}
	checkDeck(2)
	active, err := q.GetCardsByNoteID(ctx, note.ID)
	if err != nil || len(active) != 2 || active[0].ID != cards[0].ID || active[1].Template != "cloze_3" {
		t.Fatalf("edited cards %v, %v", active, err)
	}
	if _, err = editor.UpdateNote(ctx, u.ID, note.PublicID, original); err != nil {
		t.Fatal(err)
	}
	checkDeck(1)
	var logs int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM review_logs WHERE card_id = $1", cards[1].ID).Scan(&logs); err != nil || logs != 1 {
		t.Fatalf("expected one preserved review, got %d, %v", logs, err)
	}
}
