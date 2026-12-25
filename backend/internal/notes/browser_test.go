package notes_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	pb "github.com/roarc/orin/api/go/note/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/rs/xid"
)

func TestBrowseAndUndo(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL not set")
	}
	conn, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := t.Context()
	s := notes.NewService(conn)
	q := db.New(conn)
	library := decks.NewService(q)
	account := func() (int64, string) {
		t.Helper()
		var uid int64
		if err := conn.QueryRow("INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'demo','demo') RETURNING id", xid.New().String()).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		d, err := library.CreateDeck(ctx, uid, "French", "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.CreateNote(ctx, uid, d.PublicID, "basic0000000000000000001", map[string]string{"front": "Hello", "back": "Bonjour"}); err != nil {
			t.Fatal(err)
		}
		return uid, d.PublicID
	}
	uid, deck := account()
	foreign, other := account()
	defer conn.Exec("DELETE FROM users WHERE id IN ($1,$2)", uid, foreign)
	dest, err := library.CreateDeck(ctx, uid, "New", "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.CreateNote(ctx, uid, dest.PublicID, "basic0000000000000000001", map[string]string{"front": "hello!", "back": "salut"}); err != nil {
		t.Fatal(err)
	}
	find := func(filter, query string, n int32) *pb.BrowseResponse {
		t.Helper()
		res, err := s.Browse(ctx, uid, &pb.BrowseRequest{Filter: filter, Query: query})
		if err != nil || res.Total != n {
			t.Fatal(filter, res, err)
		}
		return res
	}
	find("duplicates", "", 2)
	item := find("new", "ONJ", 1).Hits[0].Note
	if item.DeckId != deck {
		t.Fatal(item)
	}
	yes := true
	text := "Bonjour tout le monde"
	change := &pb.NoteChange{Id: item.Id, Revision: item.Revision, DeckId: &dest.PublicID, Back: &text, Suspended: &yes}
	if _, err = s.Batch(ctx, foreign, []*pb.NoteChange{change}); !errors.Is(err, notes.ErrConflict) {
		t.Fatal(err)
	}
	bad := &pb.NoteChange{Id: "zzz", Revision: "1", DeckId: &other}
	if _, err = s.Batch(ctx, uid, []*pb.NoteChange{change, bad}); !errors.Is(err, notes.ErrConflict) {
		t.Fatal("expected rollback", err)
	}
	bad.Id, bad.Revision = item.Id, item.Revision
	if _, err = s.Batch(ctx, uid, []*pb.NoteChange{bad}); !errors.Is(err, notes.ErrConflict) {
		t.Fatal("foreign deck", err)
	}
	out, err := s.Batch(ctx, uid, []*pb.NoteChange{change})
	if err != nil {
		t.Fatal(err)
	}
	if h := find("suspended", "monde", 1).Hits[0]; h.Due || h.Note.DeckId != dest.PublicID {
		t.Fatal(h)
	}
	queue, err := reviews.NewService(q).GetCards(ctx, uid, "", 1, 10, 0)
	if err != nil || len(queue) != 1 {
		t.Fatal(queue, err)
	}
	if _, err = s.Batch(ctx, uid, []*pb.NoteChange{change}); !errors.Is(err, notes.ErrConflict) {
		t.Fatal("replayed edit", err)
	}
	if _, err = s.Batch(ctx, uid, out.Undo); err != nil {
		t.Fatal(err)
	}
	restored := find("due", "Bonjour", 1).Hits[0].Note
	if restored.DeckId != deck || restored.Fields["back"] != "Bonjour" {
		t.Fatal(restored)
	}
	deleted, err := s.Batch(ctx, uid, []*pb.NoteChange{{Id: item.Id, Revision: restored.Revision, Trashed: &yes}})
	if err != nil {
		t.Fatal(err)
	}
	find("", "", 1)
	find("trash", "Bonjour", 1)
	if _, err = s.Batch(ctx, uid, deleted.Undo); err != nil {
		t.Fatal(err)
	}
	find("due", "", 2)
}
