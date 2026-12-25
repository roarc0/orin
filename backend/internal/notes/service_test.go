package notes_test

import (
	"bytes"
	"database/sql"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	pb "github.com/roarc/orin/api/go/note/v1"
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
	deck, err := library.CreateDeck(ctx, u.ID, "Geography", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer library.DeleteDeck(ctx, u.ID, deck.PublicID)

	editor := notes.NewService(conn)
	t.Run("multiple directions preserve schedules", func(t *testing.T) {
		fields := map[string]string{"front": "Hello", "back": "Ciao", "orin_layout": `{"name":"Greeting","fields":[{"key":"front","label":"Term","cue":true},{"key":"back","label":"Answer"}],"reverse":true,"listen":true}`}
		n, err := editor.CreateNote(ctx, u.ID, deck.PublicID, "basic0000000000000000001", fields)
		if err != nil {
			t.Fatal(err)
		}
		defer editor.DeleteNote(ctx, u.ID, n.PublicID)
		cards, _ := q.GetCardsByNoteID(ctx, n.ID)
		if len(cards) != 3 {
			t.Fatal(cards)
		}
		if _, err = conn.Exec("UPDATE cards SET lapses=4 WHERE note_id=$1 AND template='reverse'", n.ID); err != nil {
			t.Fatal(err)
		}
		raw := fields["orin_layout"]
		delete(fields, "orin_layout")
		if _, err = editor.UpdateNote(ctx, u.ID, n.PublicID, "", fields); err != nil {
			t.Fatal(err)
		}
		active, _ := q.GetCardsByNoteID(ctx, n.ID)
		if len(active) != 1 || active[0].Template != "front" {
			t.Fatal(active)
		}
		fields["orin_layout"] = raw
		if _, err = editor.UpdateNote(ctx, u.ID, n.PublicID, "", fields); err != nil {
			t.Fatal(err)
		}
		restored, _ := q.GetCardsByNoteID(ctx, n.ID)
		if len(restored) != 3 || restored[2].ID != cards[2].ID || restored[2].Lapses != 4 {
			t.Fatal(restored)
		}
	})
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
	if err := editor.SetNoteFlag(ctx, u.ID, note.PublicID, true); err != nil {
		t.Fatal(err)
	}
	if err := editor.SetNoteFlag(ctx, -1, note.PublicID, false); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("another user could change the flag: %v", err)
	}
	if rows, err := editor.ListNotes(ctx, -1, "", true); err != nil || len(rows) != 0 {
		t.Fatalf("foreign flags: %v, %v", rows, err)
	}
	if _, err := editor.UpdateNote(ctx, u.ID, note.PublicID, "", map[string]string{"text": "{{c1::"}); err == nil {
		t.Fatal("accepted invalid edit")
	}
	flags, err := editor.ListNotes(ctx, u.ID, "", true)
	if err != nil || len(flags) != 1 || flags[0].PublicID != note.PublicID || flags[0].DeckPublicID != deck.PublicID {
		t.Fatalf("expected one flagged note after failed edit: %v, %v", flags, err)
	}
	siblings, err := trainer.GetCards(ctx, u.ID, deck.PublicID, 2, 10, 0)
	if err != nil || len(siblings) != 2 || !siblings[0].Flagged || !siblings[1].Flagged {
		t.Fatalf("missing flag on sibling cards: %v, %v", siblings, err)
	}
	checkDeck(1)
	if _, err = editor.UpdateNote(ctx, u.ID, note.PublicID, flags[0].Revision, map[string]string{"text": "{{c1::Rome}} in {{c3::Italy}}"}); err != nil {
		t.Fatal(err)
	}
	checkDeck(2)
	if flags, err := editor.ListNotes(ctx, u.ID, "", true); err != nil || len(flags) != 0 {
		t.Fatalf("flag remained after successful edit: %v, %v", flags, err)
	}
	if _, e := editor.GetNote(ctx, -1, note.PublicID); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal("foreign note", e)
	}
	if _, e := editor.UpdateNote(ctx, u.ID, note.PublicID, flags[0].Revision, original); !errors.Is(e, notes.ErrConflict) {
		t.Fatal("stale edit", e)
	}
	active, err := q.GetCardsByNoteID(ctx, note.ID)
	if err != nil || len(active) != 2 || active[0].ID != cards[0].ID || active[1].Template != "cloze_3" {
		t.Fatalf("edited cards %v, %v", active, err)
	}
	if _, err = editor.UpdateNote(ctx, u.ID, note.PublicID, "", original); err != nil {
		t.Fatal(err)
	}
	checkDeck(1)
	var logs int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM review_logs WHERE card_id = $1", cards[1].ID).Scan(&logs); err != nil || logs != 1 {
		t.Fatalf("expected one preserved review, got %d, %v", logs, err)
	}

	t.Run("paste previews, rechecks duplicates and preserves invalid lines", func(t *testing.T) {
		req := &pb.PasteNotesRequest{DeckId: deck.PublicID, Text: "One\tUno\r\n<b>ONE</b>\t1\nmissing tab\nTwo\tDue\nThree\t\nExtra\tcolumn\there"}
		if _, err := editor.Paste(ctx, -1, req); !errors.Is(err, notes.ErrConflict) {
			t.Fatal("foreign preview", err)
		}
		preview, e := editor.Paste(ctx, u.ID, req)
		if e != nil || len(preview.Rows) != 6 || preview.Saved != 0 || preview.Rows[1].Issue != "Repeated here" {
			t.Fatal(preview, e)
		}
		checkDeck(1)
		oversized := &pb.PasteNotesRequest{DeckId: deck.PublicID, Text: "One\tUno\n" + strings.Repeat("Other\tAltro\n", 200), Lines: []int32{1}}
		if _, e := editor.Paste(ctx, u.ID, oversized); !errors.Is(e, notes.ErrPaste) {
			t.Fatal("oversized batch", e)
		}
		checkDeck(1)
		req.Lines = []int32{1, 4}
		if _, err := editor.Paste(ctx, -1, req); !errors.Is(err, notes.ErrConflict) {
			t.Fatal("foreign write", err)
		}
		for _, count := range []int32{2, 0} {
			result, e := editor.Paste(ctx, u.ID, req)
			if e != nil || result.Saved != count || result.Rows[2].Issue == "" || result.Rows[4].Issue == "" || result.Rows[5].Issue == "" {
				t.Fatal(result, e)
			}
		}
	})

	t.Run("masked cards are atomic, scoped and safe to retry", func(t *testing.T) {
		var buf bytes.Buffer
		if e := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 50, 50)), nil); e != nil {
			t.Fatal(e)
		}
		req := &pb.MaskNotesRequest{DeckId: deck.PublicID, Jpeg: buf.Bytes(), Masks: []*pb.ImageMask{{Right: 20, Bottom: 20, Label: "Secret"}, {Left: 25, Right: 51, Bottom: 25}}}
		if _, e := editor.Mask(ctx, -1, req); !errors.Is(e, sql.ErrNoRows) {
			t.Fatal(e)
		}
		if _, e := editor.Mask(ctx, u.ID, req); !errors.Is(e, notes.ErrMask) {
			t.Fatal(e)
		}
		req.Masks[1].Right = 50
		for _, count := range []int32{2, 0} {
			if r, e := editor.Mask(ctx, u.ID, req); e != nil || r.Saved != count {
				t.Fatal(r, e)
			}
		}
	})
}
