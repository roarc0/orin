package exporters_test

import (
	"testing"

	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

func TestAnkiAPKGExportImport_RoundTripBasicCards(t *testing.T) {
	input := exporters.ExportInput{
		Decks: []exporters.DeckExport{
			{
				ID: "deck1", Name: "Core Concepts", Description: "Basics",
				Notes: []exporters.NoteExport{
					{
						ID:       "note1",
						CardType: "basic",
						Fields:   map[string]string{"front": "Question", "back": "Answer"},
					},
				},
			},
		},
	}

	data, err := exporters.ExportAnkiAPKG(input)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Fatal("expected non-empty apkg")
	}

	imported, err := exporters.ImportAnkiAPKG(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported.Decks) != 1 {
		t.Fatalf("expected 1 deck, got %d", len(imported.Decks))
	}
	if imported.Decks[0].Name != "Core Concepts" {
		t.Fatalf("expected deck name Core Concepts, got %q", imported.Decks[0].Name)
	}
	if len(imported.Decks[0].Notes) != 1 {
		t.Fatalf("expected 1 note, got %d", len(imported.Decks[0].Notes))
	}
	fields := imported.Decks[0].Notes[0].Fields
	if fields["front"] != "Question" || fields["back"] != "Answer" {
		t.Fatalf("unexpected fields: %#v", fields)
	}
}
