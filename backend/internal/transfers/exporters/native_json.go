package exporters

import (
	"encoding/json"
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
		nd := nativeDeck{ID: d.ID, Name: d.Name, Description: d.Description}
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
