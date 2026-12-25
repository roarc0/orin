package exporters_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

func TestNativeJSONExport_Structure(t *testing.T) {
	input := exporters.ExportInput{
		Decks: []exporters.DeckExport{
			{
				ID: "deck1", Name: "My Deck", Description: "",
				Notes: []exporters.NoteExport{
					{
						ID: "note1", CardType: "basic",
						Fields: map[string]string{"front": "Q", "back": "A"},
						Cards: []exporters.CardExport{
							{ID: "card1", Template: "front", DueAt: time.Now(), IntervalDays: 1, EaseFactor: 2.5},
						},
					},
				},
			},
		},
	}

	data, err := exporters.ExportNativeJSON(input)
	if err != nil {
		t.Fatal(err)
	}

	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	if out["version"] != "2" {
		t.Errorf("want version 2, got %v", out["version"])
	}
	decks, ok := out["decks"].([]any)
	if !ok || len(decks) != 1 {
		t.Fatal("expected 1 deck in output")
	}
}

func TestNativeJSONExportImport_RoundTripBasicCards(t *testing.T) {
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

	data, err := exporters.ExportNativeJSON(input)
	if err != nil {
		t.Fatal(err)
	}

	imported, err := exporters.ImportNativeJSON(data)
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

func TestNativeJSONExportImport_KeepsDeckAppearance(t *testing.T) {
	input := exporters.ExportInput{
		Decks: []exporters.DeckExport{{ID: "deck1", Name: "Italian", Color: "accent", Icon: "languages"}},
	}
	data, err := exporters.ExportNativeJSON(input)
	if err != nil {
		t.Fatal(err)
	}
	result, err := exporters.ImportNativeJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Decks[0]; got.Color != "accent" || got.Icon != "languages" {
		t.Errorf("want accent/languages, got %q/%q", got.Color, got.Icon)
	}
}

func TestBackupVersionsAndValidation(t *testing.T) {
	legacy, err := exporters.ImportNativeJSON([]byte(`{"version":"1","decks":[{"name":"Old","notes":[{"fields":{"front":"Q","back":"A"}}]}]}`))
	if err != nil || legacy.Totals.Cards != 1 || legacy.Totals.Reviews != 0 {
		t.Fatal(legacy, err)
	}
	for _, bad := range []string{
		`{"version":"3","decks":[]}`,
		`{"version":"1","decks":[{"name":"Old","notes":[{"card_type":"unsupported","fields":{"front":"Q"}}]}]}`,
		`{"version":"2","scope":"user","exported_at":"2026-01-02T10:00:00Z","decks":[{"name":"Lost"}],"totals":{"decks":1,"notes":42}}`,
		`{"version":"1","decks":[`,
	} {
		if _, err := exporters.ImportNativeJSON([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
