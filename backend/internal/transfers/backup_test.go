package transfers_test

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
	"github.com/rs/xid"
)

func TestLibraryRecovery(t *testing.T) {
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
	conn.SetMaxOpenConns(1)
	svc := transfers.NewService(conn)
	const format = "TRANSFER_FORMAT_NATIVE_JSON"
	const scope = "TRANSFER_SCOPE_USER"
	account := func() int64 {
		t.Helper()
		var uid int64
		if err := conn.QueryRowContext(ctx, `INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'archive@example.test','Archive') RETURNING id`, xid.New().String()).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		return uid
	}
	owner, other := account(), account()
	defer conn.ExecContext(ctx, "DELETE FROM users WHERE id IN ($1,$2)", owner, other)
	defer conn.ExecContext(ctx, "DELETE FROM transfer_jobs WHERE user_id IN ($1,$2)", owner, other)
	at := time.Date(2026, 1, 1, 14, 30, 1, 123456000, time.UTC)
	history := []exporters.ReviewExport{{Rating: 1, IntervalDays: 1, EaseFactor: 2.1, ReviewedAt: at.Add(-24 * time.Hour)}, {Rating: 3, IntervalDays: 4.5, EaseFactor: 2.2, ReviewedAt: at}}
	current := exporters.CardExport{ID: "first", Template: "cloze_1", DueAt: at.Add(108 * time.Hour), IntervalDays: 4.5, EaseFactor: 2.2, Repetitions: 3, Lapses: 1, LastReviewedAt: &at, Reviews: history}
	retired := current
	retired.ID, retired.Template, retired.Retired = "second", "cloze_2", true
	note := exporters.NoteExport{ID: "note", CardType: "cloze", Flagged: true, Suspended: true, Fields: map[string]string{"text": "{{c1::שלום}}", "source": "book"}, Cards: []exporters.CardExport{current, retired}}
	limit := int32(0)
	data, err := exporters.ExportNativeJSON(exporters.ExportInput{Decks: []exporters.DeckExport{
		{ID: "a", Name: "Empty"}, {ID: "b", Name: "Language", Topics: "A, B", NewLimit: &limit, StudyZone: "Europe/Rome", Archived: true, Pinned: true, Color: "primary", Icon: "languages", Notes: []exporters.NoteExport{note}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	totals := exporters.Totals{Decks: 2, Notes: 1, Cards: 1, Retired: 1, Reviews: 4}
	restore := func(uid int64, data []byte) {
		t.Helper()
		res, err := svc.CreateImport(ctx, uid, format, scope, data)
		if err != nil || res.Totals != totals {
			t.Fatal(res, err)
		}
	}
	restore(owner, data)
	if _, err = conn.ExecContext(ctx, "INSERT INTO decks(public_id,user_id,name) VALUES($1,$2,'Private'),($3,$2,'Language')", xid.New().String(), other, xid.New().String()); err != nil {
		t.Fatal(err)
	}
	backup, err := svc.CreateExport(ctx, owner, format, scope, "")
	if err != nil || bytes.Contains(backup.Data, []byte("Private")) {
		t.Fatal("wrong owner", err)
	}
	decoded, err := exporters.ImportNativeJSON(backup.Data)
	if err != nil || decoded.Totals != totals {
		t.Fatal(decoded, err)
	}
	if _, err = svc.GetExport(ctx, other, backup.Job.PublicID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign job", err)
	}
	if _, err = svc.CreateExport(ctx, other, format, "TRANSFER_SCOPE_DECK", decoded.Decks[0].ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign deck", err)
	}
	target := decoded.Decks[0].ID
	if decoded.Decks[0].Archived {
		target = decoded.Decks[1].ID
	}
	basic := exporters.NoteExport{ID: "first", CardType: "basic", Fields: map[string]string{"front": "Question", "back": "First"}}
	dup := exporters.NoteExport{ID: "dup", CardType: "basic", Fields: map[string]string{"front": "<b>QUESTION</b>", "back": "Other answer"}}
	pkg, e := exporters.ExportAnkiAPKG(exporters.ExportInput{Decks: []exporters.DeckExport{{Name: "Example", Notes: []exporters.NoteExport{basic, dup}}}})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = svc.PreviewAnki(ctx, other, pkg, target); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
	if _, e = svc.ImportInto(ctx, other, "TRANSFER_FORMAT_ANKI_APKG", scope, pkg, target, true); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
	preview, e := svc.PreviewAnki(ctx, owner, pkg, target)
	if e != nil || preview.Duplicates != 1 || preview.Notes != 2 {
		t.Fatal(preview, e)
	}
	merged, e := svc.ImportInto(ctx, owner, "TRANSFER_FORMAT_ANKI_APKG", scope, pkg, target, true)
	if e != nil || merged.Notes != 1 || merged.Skipped != 1 || merged.Decks != 0 {
		t.Fatal(merged, e)
	}
	if _, e = svc.GetImport(ctx, other, merged.Job.PublicID); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal("private import visible", e)
	}
	preview, e = svc.PreviewAnki(ctx, owner, pkg, target)
	if e != nil || preview.Duplicates != 2 {
		t.Fatal(preview, e)
	}
	restore(other, backup.Data)
	var restoredID string
	if err = conn.QueryRowContext(ctx, "SELECT public_id FROM decks WHERE user_id=$1 AND name='Language (2)'", other).Scan(&restoredID); err != nil {
		t.Fatal(err)
	}
	single, err := svc.CreateExport(ctx, other, format, "TRANSFER_SCOPE_DECK", restoredID)
	if err != nil {
		t.Fatal(err)
	}
	copy, err := exporters.ImportNativeJSON(single.Data)
	if err != nil || copy.Scope != "deck" || len(copy.Decks) != 1 {
		t.Fatal(copy, err)
	}
	d := copy.Decks[0]
	if d.NewLimit == nil || *d.NewLimit != 0 || !d.Archived || !d.Pinned || d.StudyZone != "Europe/Rome" || d.Topics != "A, B" || d.Color != "primary" || d.Icon != "languages" || d.Description != "" || len(d.Notes) != 1 {
		t.Fatal(d)
	}
	got := d.Notes[0]
	if len(got.Cards) != 2 {
		t.Fatal(got)
	}
	got.ID, got.Cards[0].ID, got.Cards[1].ID = note.ID, current.ID, retired.ID
	if !reflect.DeepEqual(got, note) {
		t.Fatalf("round trip changed the note or history: %+v", got)
	}
	// A connection-local table fails only when the first review is written.
	// The real tables and other sessions are unaffected.
	if _, err = conn.ExecContext(ctx, "CREATE TEMP TABLE review_logs (LIKE public.review_logs INCLUDING IDENTITY, CHECK (rating=0))"); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.CreateImport(ctx, owner, format, scope, backup.Data); err == nil {
		t.Fatal("expected late failure")
	}
	var decks, notes, cards int
	err = conn.QueryRowContext(ctx, `SELECT count(distinct d.id),count(distinct n.id),count(c.id) FROM decks d LEFT JOIN notes n ON n.deck_id=d.id LEFT JOIN cards c ON c.note_id=n.id WHERE d.user_id=$1`, owner).Scan(&decks, &notes, &cards)
	if err != nil || decks != 2 || notes != 2 || cards != 3 {
		t.Fatal("partial library", decks, notes, cards, err)
	}
}
