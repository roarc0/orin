package exporters

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestImportAnkiUnnamedCloze(t *testing.T) {
	path := filepath.Join(t.TempDir(), "collection.anki2")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := createAnkiSchema(db); err != nil {
		t.Fatal(err)
	}
	if err := insertAnkiCollection(db, ExportInput{}); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`
 UPDATE col SET models = '{}', crt = 1609459200;
 INSERT INTO notes VALUES (1, 'source', 42, 0, -1, '', '{{c1::One}} and {{c2::Two}}' || char(31) || 'Extra', '', 0, 0, '');
 INSERT INTO cards VALUES
 (1, 1, 1, 0, 0, -1, 2, 2, 3, 5, 2500, 1, 0, 0, 0, 0, 0, ''),
 (2, 1, 1, 1, 0, -1, 2, 2, 4, 6, 2500, 1, 0, 0, 0, 0, 0, '');`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := zipAnkiPackage(raw, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ImportAnkiAPKG(pkg)
	if err != nil {
		t.Fatal(err)
	}
	n := res.Decks[0].Notes[0]
	if n.CardType != "cloze" || n.Fields["text"] != n.Fields["field_1"] || n.Fields["back"] != "Extra" || len(n.Cards) != 2 || n.Cards[0].Template != "cloze_1" || n.Cards[1].Template != "cloze_2" {
		t.Fatalf("unexpected note: %+v", n)
	}
	if !n.Cards[1].DueAt.Equal(time.Date(2021, 1, 5, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected due date %v", n.Cards[1].DueAt)
	}
}

func TestRichFieldsRoundTrip(t *testing.T) {
	front := `<table><tbody><tr><th>One</th><td>\(x^2\)</td></tr></tbody></table>`
	back := `<ul><li><b>Example</b></li></ul><img src="data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="><audio controls src="data:audio/wav;base64,UklGRi4uLi5XQVZFZm10IA=="></audio>`
	pkg, err := ExportAnkiAPKG(ExportInput{Decks: []DeckExport{{Name: "Rich", Notes: []NoteExport{{ID: "rich", Fields: map[string]string{"front": front, "back": back}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ImportAnkiAPKG(pkg)
	if err != nil {
		t.Fatal(err)
	}
	fields := res.Decks[0].Notes[0].Fields
	if fields["front"] != front || fields["back"] != back {
		t.Fatal(fields)
	}
}

func TestUnsafeArchiveEntries(t *testing.T) {
	for _, name := range []string{"../outside", "/absolute", "..\\outside", "collection.anki2"} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for _, n := range []string{"collection.anki2", name} {
			if _, err := z.Create(n); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		if err := unzipCollection(buf.Bytes(), filepath.Join(t.TempDir(), "out")); err == nil {
			t.Fatal("accepted", name)
		}
	}
}
