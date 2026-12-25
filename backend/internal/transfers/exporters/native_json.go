package exporters

import (
	"encoding/json"
	"fmt"
	"time"
)

type ExportInput struct {
	UserEmail   string
	DisplayName string
	Decks       []DeckExport
}

type DeckExport struct {
	ID          string
	Name        string
	Description string
	Color       string
	Icon        string
	Notes       []NoteExport
}

type NoteExport struct {
	ID       string
	CardType string
	Fields   map[string]string
	Cards    []CardExport
}

type CardExport struct {
	ID           string
	Template     string
	DueAt        time.Time
	IntervalDays float64
	EaseFactor   float64
	Repetitions  int
	Lapses       int
}

type nativeExport struct {
	Version    string       `json:"version"`
	ExportedAt time.Time    `json:"exported_at"`
	Scope      string       `json:"scope"`
	User       nativeUser   `json:"user"`
	Decks      []nativeDeck `json:"decks"`
}

type nativeUser struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
}

type nativeDeck struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Color       string       `json:"color,omitempty"`
	Icon        string       `json:"icon,omitempty"`
	Notes       []nativeNote `json:"notes"`
}

type nativeNote struct {
	ID       string            `json:"id"`
	CardType string            `json:"card_type"`
	Fields   map[string]string `json:"fields"`
	Cards    []nativeCard      `json:"cards"`
}

type nativeCard struct {
	ID           string    `json:"id"`
	Template     string    `json:"template"`
	DueAt        time.Time `json:"due_at"`
	IntervalDays float64   `json:"interval_days"`
	EaseFactor   float64   `json:"ease_factor"`
	Repetitions  int       `json:"repetitions"`
	Lapses       int       `json:"lapses"`
}

func ExportNativeJSON(input ExportInput) ([]byte, error) {
	out := nativeExport{
		Version:    "1",
		ExportedAt: time.Now().UTC(),
		Scope:      "user",
		User:       nativeUser{Email: input.UserEmail, DisplayName: input.DisplayName},
	}
	for _, d := range input.Decks {
		nd := nativeDeck{ID: d.ID, Name: d.Name, Description: d.Description, Color: d.Color, Icon: d.Icon}
		for _, n := range d.Notes {
			nn := nativeNote{ID: n.ID, CardType: n.CardType, Fields: n.Fields}
			for _, c := range n.Cards {
				nn.Cards = append(nn.Cards, nativeCard{
					ID:           c.ID,
					Template:     c.Template,
					DueAt:        c.DueAt,
					IntervalDays: c.IntervalDays,
					EaseFactor:   c.EaseFactor,
					Repetitions:  c.Repetitions,
					Lapses:       c.Lapses,
				})
			}
			nd.Notes = append(nd.Notes, nn)
		}
		out.Decks = append(out.Decks, nd)
	}
	return json.MarshalIndent(out, "", "  ")
}

func ImportNativeJSON(data []byte) (*ImportResult, error) {
	var input nativeExport
	if err := json.Unmarshal(data, &input); err != nil {
		return nil, err
	}
	if input.Version == "" {
		return nil, fmt.Errorf("native JSON import is missing version")
	}

	out := &ImportResult{Decks: make([]ImportedDeck, 0, len(input.Decks))}
	for _, deck := range input.Decks {
		importedDeck := ImportedDeck{Name: deck.Name, Description: deck.Description, Color: deck.Color, Icon: deck.Icon}
		for _, note := range deck.Notes {
			fields := note.Fields
			if fields == nil {
				fields = map[string]string{}
			}
			cardType := note.CardType
			if cardType == "" {
				cardType = "basic"
			}
			importedNote := ImportedNote{CardType: cardType, Fields: fields, SourceID: note.ID}
			for _, card := range note.Cards {
				importedNote.Cards = append(importedNote.Cards, ImportedCard{
					Template:     card.Template,
					DueAt:        card.DueAt,
					IntervalDays: card.IntervalDays,
					EaseFactor:   card.EaseFactor,
					Repetitions:  card.Repetitions,
					Lapses:       card.Lapses,
				})
			}
			importedDeck.Notes = append(importedDeck.Notes, importedNote)
		}
		out.Decks = append(out.Decks, importedDeck)
	}
	return out, nil
}
