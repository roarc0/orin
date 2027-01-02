package reviews_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/stdlib"
	pb "github.com/roarc/orin/api/go/review/v1"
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
	t.Run("resume is scoped and rejects stale writes", func(t *testing.T) {
		ids := []string{queue[0].PublicID}
		if got, e := trainer.ByIDs(ctx, other, ids); e != nil || len(got) != 0 {
			t.Fatal("cross-account resume", e)
		}
		if got, e := trainer.ByIDs(ctx, owner, ids); e != nil || len(got) != 1 || got[0].PublicID != ids[0] {
			t.Fatal("missing card", e)
		}
		svc := users.NewService(q)
		data := `{"typed":"unfinished"}`
		saved, e := svc.SyncProgress(ctx, owner, "study", &data, 0)
		if e != nil || saved.Revision != 1 {
			t.Fatal("save", e)
		}
		if got, e := svc.SyncProgress(ctx, other, "study", nil, 0); e != nil || got.Payload != "" || got.Revision != 0 {
			t.Fatal("cross-account progress", e)
		}
		if _, e := svc.SyncProgress(ctx, owner, "study", &data, 0); !errors.Is(e, users.ErrConflict) {
			t.Fatal("stale create", e)
		}
		empty := ""
		if got, e := svc.SyncProgress(ctx, owner, "study", &empty, 1); e != nil || got.Revision != 2 {
			t.Fatal("clear", e)
		}
		if _, e := svc.SyncProgress(ctx, owner, "study", &data, 1); !errors.Is(e, users.ErrConflict) {
			t.Fatal("stale update", e)
		}
		if _, e := svc.SyncProgress(ctx, owner, "draft/not-owned", &data, 0); !errors.Is(e, users.ErrConflict) {
			t.Fatal("unowned draft", e)
		}
	})
	for i, card := range queue {
		if card.DeckPublicID != first && card.DeckPublicID != second {
			t.Fatal("returned another user's card")
		}
		if i == 1 && card.NotePublicID == queue[0].NotePublicID {
			t.Fatal("adjacent cloze siblings despite an available second deck")
		}
	}
	cardID := queue[0].PublicID
	if rows, e := trainer.GetCards(ctx, other, first, 2, 10, 0); e != nil || len(rows) > 0 {
		t.Fatal("private deck visible", e)
	}
	if _, e := trainer.SubmitReview(ctx, other, cardID, reviews.RatingEasy); e == nil {
		t.Fatal("graded another account's card")
	}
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
	// Ratings made under Classic should inform FSRS without rewriting the due date.
	if _, err := conn.ExecContext(ctx, "UPDATE review_logs SET reviewed_at=NOW()-interval '30 days' WHERE id=$1", secondGrade.ReviewID); err != nil {
		t.Fatal(err)
	}
	prefs := &pb.StudySettings{Fsrs: true, Retention: 90}
	if _, err := trainer.Plan(ctx, owner, prefs, true); err != nil {
		t.Fatal(err)
	}
	intervals, err := trainer.Preview(ctx, owner, queue)
	if err != nil || intervals[cardID][3] <= intervals[queue[1].PublicID][3] {
		t.Fatal("history did not affect interval", intervals, err)
	}
	if otherStats, e := trainer.Stats(ctx, other, time.Now(), time.UTC); e != nil || otherStats.Settings.Fsrs {
		t.Fatal("preferences leaked", e)
	}
	prefs.Retention = 97
	if _, err := trainer.Plan(ctx, owner, prefs, true); err != nil {
		t.Fatal(err)
	}
	shorter, e := trainer.Preview(ctx, owner, queue)
	if e != nil || shorter[cardID][3] >= intervals[cardID][3] {
		t.Fatal("retention did not shorten interval", shorter, e)
	}
}

func TestDailyLimitAndArchive(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	q := dbsqlc.New(conn)
	user, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: xid.New().String(), Email: "limit@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	uid := user.ID
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	library := decks.NewService(q)
	trainer := reviews.NewService(q)
	limit := int32(1)
	d, err := library.CreateWithSettings(ctx, uid, decks.NewDeck{Name: "Study", Topics: "Examples", NewLimit: &limit, Zone: "Europe/Rome"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = notes.NewService(conn).CreateNote(ctx, uid, d.PublicID, "cloze0000000000000000001", map[string]string{"text": "{{c1::One}} {{c2::Two}}"})
	if err != nil {
		t.Fatal(err)
	}
	check := func(expected int) string {
		t.Helper()
		row, e := library.GetDeck(ctx, uid, d.PublicID)
		if e != nil || row.DueCount != int32(expected) || row.NewCount != int32(expected) {
			t.Fatal(row, e)
		}
		cards, e := trainer.GetCards(ctx, uid, "", 1, 10, 0)
		if e != nil || len(cards) != expected {
			t.Fatal(cards, e)
		}
		stats, e := trainer.Stats(ctx, uid, time.Now(), time.UTC)
		if e != nil || len(stats.Decks) != 1 || stats.Decks[0].Due != int32(expected) {
			t.Fatal(stats, e)
		}
		if len(cards) > 0 {
			return cards[0].PublicID
		}
		return ""
	}
	card := check(1)
	settings := &pb.StudySettings{Fsrs: true, Retention: 90, DailyGoal: 25}
	preview, e := trainer.Plan(ctx, uid, settings, false)
	if e != nil || preview.Sample != 1 {
		t.Fatal(preview, e)
	}
	if _, e = trainer.Plan(ctx, uid, settings, true); e != nil {
		t.Fatal(e)
	}
	rows, e := trainer.Queue(ctx, uid, "", 1, 10, 0, "", "Examples")
	if e != nil || len(rows) != 1 {
		t.Fatal(rows, e)
	}
	intervals, e := trainer.Preview(ctx, uid, rows)
	if e != nil || len(intervals[card]) != 4 || intervals[card][3] <= 1 {
		t.Fatal(intervals, e)
	}
	stale, e := trainer.Grade(ctx, uid, card, reviews.RatingGood, rows[0].DueAt.Add(-time.Hour))
	if e != nil || stale.ReviewID != 0 {
		t.Fatal(stale, e)
	}
	check(1)
	result, err := trainer.SubmitReview(ctx, uid, card, reviews.RatingAgain)
	if err != nil || result.ReviewID == 0 {
		t.Fatal(err)
	}
	check(0)
	recent, e := trainer.Queue(ctx, uid, "", 2, 10, 0, "recent", "Examples")
	if e != nil || len(recent) != 1 || recent[0].IntervalDays != intervals[card][1] || recent[0].IntervalDays < 1 {
		t.Fatal(recent, e)
	}
	weak, e := trainer.Queue(ctx, uid, "", 2, 10, 0, "weak", "Examples")
	if e != nil || len(weak) != 0 {
		t.Fatal(weak, e)
	}
	stats, e := trainer.Stats(ctx, uid, time.Now(), time.UTC)
	suggested, e2 := trainer.Queue(ctx, uid, "", 2, 10, 0, "coach", "Another, Examples")
	if e2 != nil || len(suggested) != 1 || suggested[0].PublicID != card || stats.Decks[0].Recommended != 1 {
		t.Fatal(suggested, e2, stats)
	}
	if got, e := trainer.Queue(ctx, -1, "", 2, 10, 0, "coach", ""); e != nil || len(got) != 0 {
		t.Fatal("foreign recommendation", e)
	}
	if e != nil || stats.Settings.DailyGoal != 25 || !stats.Settings.Fsrs {
		t.Fatal(stats, e)
	}
	settings.Fsrs = false
	if _, e = trainer.Plan(ctx, uid, settings, true); e != nil {
		t.Fatal(e)
	}
	check(0)
	practice, err := trainer.GetCards(ctx, uid, d.PublicID, 2, 10, 0)
	if err != nil || len(practice) != 2 {
		t.Fatal(err)
	}
	if err = trainer.UndoReview(ctx, uid, result.ReviewID); err != nil {
		t.Fatal(err)
	}
	check(1)
	archived := true
	if _, err = library.UpdateDeck(ctx, uid, d.PublicID, d.Name, "", decks.Appearance{Archived: &archived}); err != nil {
		t.Fatal(err)
	}
	check(0)
	if _, err = library.CreateWithSettings(ctx, -1, decks.NewDeck{Name: "Foreign", CopyFrom: d.PublicID}); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	clone, err := library.CreateWithSettings(ctx, uid, decks.NewDeck{Name: "Copy", CopyFrom: d.PublicID})
	if err != nil || clone.Archived || clone.Topics != "Examples" {
		t.Fatal(clone, err)
	}
	fresh, err := library.GetDeck(ctx, uid, clone.PublicID)
	if err != nil || fresh.CardCount != 2 || fresh.NewCount != 1 || fresh.HeldCount != 1 {
		t.Fatal(fresh, err)
	}
}

func TestSmartQueue(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	q := dbsqlc.New(conn)
	user, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: xid.New().String(), Email: "smart@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	uid := user.ID
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	trainer := reviews.NewService(q)
	addDeck := func(name string, count int, state string) string {
		t.Helper()
		d, err := decks.NewService(q).CreateDeck(ctx, uid, name, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		for range count {
			if _, err := notes.NewService(conn).CreateNote(ctx, uid, d.PublicID, "cloze0000000000000000001", map[string]string{"text": "{{c1::One}}"}); err != nil {
				t.Fatal(err)
			}
		}
		if state != "" {
			if _, err := conn.ExecContext(ctx, "UPDATE cards SET "+state+" WHERE note_id IN (SELECT n.id FROM notes n JOIN decks d ON d.id=n.deck_id WHERE d.public_id=$1)", d.PublicID); err != nil {
				t.Fatal(err)
			}
		}
		return d.PublicID
	}
	const learned = "last_reviewed_at=now()-interval '9 days', repetitions=2, interval_days=4, "
	hard := addDeck("Hard", 6, learned+"lapses=5, due_at=now()-interval '1 day'")
	regular := addDeck("Regular", 6, learned+"due_at=now()-interval '5 days'")
	fresh := addDeck("Fresh", 6, "")
	later := addDeck("Later", 2, learned+"lapses=3, due_at=now()+interval '3 days'")
	addDeck("Easy", 2, learned+"due_at=now()+interval '3 days'")

	rows, err := trainer.Smart(ctx, uid, nil, true, 50)
	if err != nil || len(rows) != 18 {
		t.Fatal(len(rows), err)
	}
	seen := map[string]int{}
	for _, r := range rows[:8] {
		seen[r.DeckPublicID]++
	}
	if rows[0].DeckPublicID != regular || seen[hard] < 2 || seen[regular] < 3 || seen[fresh] < 1 {
		t.Fatal("session is not mixed", seen)
	}
	rows, err = trainer.Smart(ctx, uid, []string{hard, fresh}, true, 50)
	if err != nil || len(rows) != 12 {
		t.Fatal(len(rows), err)
	}
	for _, r := range rows {
		if r.DeckPublicID == regular {
			t.Fatal("unselected deck in session")
		}
	}
	rows, err = trainer.Smart(ctx, uid, nil, false, 50)
	if err != nil || len(rows) != 4 || rows[0].IsDue {
		t.Fatal("refreshers should be learned cards that are not due", rows, err)
	}
	missedFirst := 0
	for range 60 {
		rows, err = trainer.Smart(ctx, uid, nil, false, 1)
		if err != nil || len(rows) != 1 {
			t.Fatal(rows, err)
		}
		if rows[0].DeckPublicID == later {
			missedFirst++
		}
	}
	if missedFirst <= 30 {
		t.Fatal("missed cards should be refreshed more often than easy ones", missedFirst)
	}
	if rows, err = trainer.Smart(ctx, -1, []string{hard}, true, 50); err != nil || len(rows) != 0 {
		t.Fatal("foreign deck visible", err)
	}
}

func TestRepeatedMissesPauseNote(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	q := dbsqlc.New(conn)
	user, err := users.NewService(q).ProvisionUser(ctx, auth.Principal{Subject: xid.New().String(), Email: "pause@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	uid := user.ID
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	trainer, editor := reviews.NewService(q), notes.NewService(conn)
	d, err := decks.NewService(q).CreateDeck(ctx, uid, "Hard", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	fields := map[string]string{"text": "{{c1::One}}"}
	note, err := editor.CreateNote(ctx, uid, d.PublicID, "cloze0000000000000000001", fields)
	if err != nil {
		t.Fatal(err)
	}
	// Grade the card as due with the given number of earlier misses.
	grade := func(lapses int, rating reviews.Rating) reviews.Result {
		t.Helper()
		if _, err := conn.ExecContext(ctx, "UPDATE cards SET lapses=$2, due_at=now()-interval '1 hour', last_reviewed_at=now()-interval '1 day' WHERE note_id=$1", note.ID, lapses); err != nil {
			t.Fatal(err)
		}
		rows, err := trainer.Smart(ctx, uid, nil, true, 10)
		if err != nil || len(rows) != 1 {
			t.Fatal("card should be available", len(rows), err)
		}
		result, err := trainer.SubmitReview(ctx, uid, rows[0].PublicID, rating)
		if err != nil || result.ReviewID == 0 {
			t.Fatal(result, err)
		}
		return result
	}
	check := func(paused bool) {
		t.Helper()
		n, err := editor.GetNote(ctx, uid, note.PublicID)
		if err != nil || n.Suspended != paused || n.Flagged != paused {
			t.Fatalf("want paused=%v, got suspended=%v flagged=%v: %v", paused, n.Suspended, n.Flagged, err)
		}
	}
	for _, c := range []struct {
		lapses int
		rating reviews.Rating
		paused bool
	}{{6, reviews.RatingAgain, false}, {8, reviews.RatingGood, false}, {8, reviews.RatingAgain, false}, {7, reviews.RatingAgain, true}} {
		if got := grade(c.lapses, c.rating); got.Paused != c.paused {
			t.Fatal(c, got)
		}
		check(c.paused)
	}
	// Saving an edit returns the note to the queue, and a later miss can pause it again.
	if _, err := editor.UpdateNote(ctx, uid, note.PublicID, "", fields); err != nil {
		t.Fatal(err)
	}
	check(false)
	last := grade(11, reviews.RatingAgain)
	check(true)
	if err := trainer.UndoReview(ctx, uid, last.ReviewID); err != nil {
		t.Fatal(err)
	}
	check(false)
	grade(7, reviews.RatingAgain)
	if err := editor.SetNoteFlag(ctx, uid, note.PublicID, false); err != nil {
		t.Fatal(err)
	}
	check(false)
	// A note the learner suspended stays suspended after an edit.
	if _, err := conn.ExecContext(ctx, "UPDATE notes SET suspended=true WHERE id=$1", note.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.UpdateNote(ctx, uid, note.PublicID, "", fields); err != nil {
		t.Fatal(err)
	}
	if n, err := editor.GetNote(ctx, uid, note.PublicID); err != nil || !n.Suspended {
		t.Fatal("edit resumed a manually suspended note", err)
	}
}
