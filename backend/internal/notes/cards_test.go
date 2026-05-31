package notes_test

import (
	"testing"

	"github.com/roarc/orin/backend/internal/notes"
)

func TestGenerateCardTemplates_Basic(t *testing.T) {
	templates := notes.GenerateCardTemplates("basic", map[string]string{
		"front": "What is Go?",
		"back":  "A compiled language",
	})
	if len(templates) != 1 {
		t.Fatalf("want 1 card, got %d", len(templates))
	}
	if templates[0] != "front" {
		t.Errorf("want template %q got %q", "front", templates[0])
	}
}

func TestGenerateCardTemplates_Cloze(t *testing.T) {
	templates := notes.GenerateCardTemplates("cloze", map[string]string{
		"text": "{{c1::Paris}} is the capital of {{c2::France}}.",
	})
	if len(templates) != 2 {
		t.Fatalf("want 2 cards, got %d", len(templates))
	}
	if templates[0] != "cloze_1" || templates[1] != "cloze_2" {
		t.Errorf("unexpected templates: %v", templates)
	}
}

func TestGenerateCardTemplates_ClozeNoMarkers(t *testing.T) {
	templates := notes.GenerateCardTemplates("cloze", map[string]string{
		"text": "Paris is the capital of France.",
	})
	if len(templates) != 1 {
		t.Fatalf("want 1 fallback card, got %d", len(templates))
	}
}
