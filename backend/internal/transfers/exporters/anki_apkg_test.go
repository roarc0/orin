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
	if imported.Decks[0].Description != "Basics" {
		t.Fatalf("expected deck description Basics, got %q", imported.Decks[0].Description)
	}
	if len(imported.Decks[0].Notes) != 1 {
		t.Fatalf("expected 1 note, got %d", len(imported.Decks[0].Notes))
	}
	fields := imported.Decks[0].Notes[0].Fields
	if fields["front"] != "Question" || fields["back"] != "Answer" {
		t.Fatalf("unexpected fields: %#v", fields)
	}
	if fields["anki_guid"] == "" || fields["anki_model"] != "Orin Basic" {
		t.Fatalf("expected Anki source metadata, got %#v", fields)
	}
	if len(imported.Decks[0].Notes[0].Cards) != 1 {
		t.Fatalf("expected 1 imported card, got %d", len(imported.Decks[0].Notes[0].Cards))
	}
	card := imported.Decks[0].Notes[0].Cards[0]
	if card.Template != "front" || card.IntervalDays != 1 || card.EaseFactor != 2.5 {
		t.Fatalf("unexpected card metadata: %#v", card)
	}
}

func TestFormattedCloze(t *testing.T) {
	front := `<b>Pick</b> {{c1::A}} and {{c3::B}} < 4 & 5 > 1`
	back := `<span style="color:#3975ce">Answer</span>
<i>Example</i> <script>alert(1)</script>`
	data, err := exporters.ExportAnkiAPKG(exporters.ExportInput{Decks: []exporters.DeckExport{{Name: "Example", Notes: []exporters.NoteExport{{ID: "1", CardType: "cloze", Fields: map[string]string{"text": front, "back": back}}}}}})
	if err != nil {
		t.Fatal(err)
	}
	out, err := exporters.ImportAnkiAPKG(data)
	if err != nil {
		t.Fatal(err)
	}
	n := out.Decks[0].Notes[0]
	if n.CardType != "cloze" || n.Fields["text"] != front || n.Fields["back"] != back || len(n.Cards) != 2 || n.Cards[1].Template != "cloze_3" {
		t.Fatal(n)
	}
}
