package reviews_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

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
		d, err := library.CreateDeck(ctx, user, name, "", "", "")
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
	cardID := queue[0].PublicID
	// Exercise undo on a learned card, including a non-null review timestamp.
	if _, err := conn.ExecContext(ctx, `UPDATE cards SET
		last_reviewed_at=NOW() - INTERVAL '5 days', interval_days=4.5,
		repetitions=3, lapses=2, ease_factor=2.2 WHERE public_id=$1`, cardID); err != nil {
		t.Fatal(err)
	}
	getCard := func() dbsqlc.GetCardByPublicIDRow {
		t.Helper()
		card, err := q.GetCardByPublicID(ctx, cardID)
		if err != nil {
			t.Fatal(err)
		}
		return card
	}
	before := getCard()
	firstGrade, err := trainer.SubmitReview(ctx, owner, cardID, reviews.RatingAgain)
	if err != nil || firstGrade.ReviewID <= 0 {
		t.Fatalf("first grade %v: %v", firstGrade, err)
	}
	duplicate, err := trainer.SubmitReview(ctx, owner, cardID, reviews.RatingEasy)
	if err != nil || duplicate.ReviewID != 0 {
		t.Fatalf("duplicate grade %v: %v", duplicate, err)
	}
	if err := trainer.UndoReview(ctx, other, firstGrade.ReviewID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("foreign undo: %v", err)
	}
	if err := trainer.UndoReview(ctx, owner, firstGrade.ReviewID); err != nil {
		t.Fatal(err)
	}
	restored := getCard()
	before.UpdatedAt = restored.UpdatedAt
	if restored != before {
		t.Fatalf("undo did not restore %v: %v", before, restored)
	}
	var logs int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM review_logs WHERE card_id=$1", before.ID).Scan(&logs); err != nil || logs != 0 {
		t.Fatalf("logs after undo: %d, %v", logs, err)
	}
	if err := trainer.UndoReview(ctx, owner, firstGrade.ReviewID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("replayed undo: %v", err)
	}
	secondGrade, err := trainer.SubmitReview(ctx, owner, cardID, reviews.RatingGood)
	if err != nil {
		t.Fatal(err)
	}
	last, err := trainer.SubmitReview(ctx, owner, queue[1].PublicID, reviews.RatingHard)
	if err != nil {
		t.Fatal(err)
	}
	if err := trainer.UndoReview(ctx, owner, secondGrade.ReviewID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("stale undo: %v", err)
	}
	if err := trainer.UndoReview(ctx, owner, last.ReviewID); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "UPDATE cards SET repetitions=1 WHERE public_id=$1", queue[3].PublicID); err != nil {
		t.Fatal(err)
	}
	remaining, err := trainer.GetCards(ctx, owner, "", 1, 10, 0)
	if err != nil || len(remaining) != 3 || remaining[0].PublicID != queue[3].PublicID {
		t.Fatalf("expected the previously studied card first among 3 remaining, got %v, %v", remaining, err)
	}

	// Rome saw two different dates at these instants, across the spring DST change.
	now := time.Date(2026, 3, 29, 22, 10, 0, 0, time.UTC)
	rome, err := time.LoadLocation("Europe/Rome")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, "UPDATE review_logs SET reviewed_at=$1 WHERE id=$2", now.Add(-15*time.Minute), secondGrade.ReviewID); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.ExecContext(ctx, "UPDATE cards SET due_at=$1 WHERE id=$2", now.Add(24*time.Hour), before.ID); err != nil {
		t.Fatal(err)
	}
	stats, err := trainer.Stats(ctx, owner, now, rome)
	if err != nil || stats.Today != "2026-03-30" || len(stats.Decks) != 2 || len(stats.Days) != 1 || stats.Days[0].DaysAgo != 1 || stats.Days[0].Reviews != 1 || stats.Days[0].Missed != 0 {
		t.Fatal(stats, err)
	}
	if stats.Decks[0].Forecast[1]+stats.Decks[1].Forecast[1] != 1 {
		t.Fatal(stats)
	}
}
