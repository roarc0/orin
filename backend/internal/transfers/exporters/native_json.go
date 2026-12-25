package exporters

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
)

type ExportInput struct {
	Scope string
	Decks []DeckExport
}

type DeckExport struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Color       string       `json:"color,omitempty"`
	Icon        string       `json:"icon,omitempty"`
	Topics      string       `json:"topics,omitempty"`
	Pinned      bool         `json:"pinned,omitempty"`
	Archived    bool         `json:"archived,omitempty"`
	NewLimit    *int32       `json:"new_limit,omitempty"`
	StudyZone   string       `json:"study_zone,omitempty"`
	Notes       []NoteExport `json:"notes"`
}

type NoteExport struct {
	ID        string            `json:"id"`
	CardType  string            `json:"card_type"`
	Fields    map[string]string `json:"fields"`
	Suspended bool              `json:"suspended,omitempty"`
	Flagged   bool              `json:"flagged,omitempty"`
	Cards     []CardExport      `json:"cards"`
}

type CardExport struct {
	ID             string         `json:"id"`
	Template       string         `json:"template"`
	DueAt          time.Time      `json:"due_at"`
	IntervalDays   float64        `json:"interval_days"`
	EaseFactor     float64        `json:"ease_factor"`
	Repetitions    int            `json:"repetitions"`
	Lapses         int            `json:"lapses"`
	LastReviewedAt *time.Time     `json:"last_reviewed_at,omitempty"`
	Retired        bool           `json:"retired,omitempty"`
	Reviews        []ReviewExport `json:"reviews,omitempty"`
}

type ReviewExport struct {
	Rating       int32     `json:"rating"`
	IntervalDays float64   `json:"interval_days"`
	EaseFactor   float64   `json:"ease_factor"`
	ReviewedAt   time.Time `json:"reviewed_at"`
}

type Totals struct {
	Decks   int32 `json:"decks"`
	Notes   int32 `json:"notes"`
	Cards   int32 `json:"cards"`
	Retired int32 `json:"retired"`
	Reviews int32 `json:"reviews"`
}

type ImportResult struct {
	Version    string       `json:"version"`
	ExportedAt time.Time    `json:"exported_at"`
	Scope      string       `json:"scope"`
	Decks      []DeckExport `json:"decks"`
	Totals     Totals       `json:"totals"`
}

var ErrBackupSize = errors.New("Orin backups are limited to 128 MiB. Export decks separately or use a server backup.")
var ErrInvalidBackup = errors.New("This file is incomplete or invalid. Choose an Orin JSON backup.")
var ErrBackupVersion = errors.New("Unsupported backup version. Choose an Orin v1 or v2 JSON file.")

func count(decks []DeckExport) Totals {
	t := Totals{Decks: int32(len(decks))}
	for _, d := range decks {
		t.Notes += int32(len(d.Notes))
		for _, n := range d.Notes {
			for _, c := range n.Cards {
				if c.Retired {
					t.Retired++
				} else {
					t.Cards++
				}
				t.Reviews += int32(len(c.Reviews))
			}
		}
	}
	return t
}

func ExportNativeJSON(input ExportInput) ([]byte, error) {
	scope := input.Scope
	if scope == "" {
		scope = "user"
	}
	if input.Decks == nil {
		input.Decks = []DeckExport{}
	}
	out := ImportResult{Version: "2", ExportedAt: time.Now().UTC(), Scope: scope, Decks: input.Decks, Totals: count(input.Decks)}
	data, err := json.Marshal(out)
	if err != nil {
		return nil, err
	}
	// Use the restore path to verify the serialized archive before download.
	reopened, err := ImportNativeJSON(data)
	if err != nil {
		return nil, err
	}
	check, err := json.Marshal(reopened)
	if err != nil || !bytes.Equal(check, data) {
		return nil, ErrInvalidBackup
	}
	return data, nil
}

func ImportNativeJSON(data []byte) (*ImportResult, error) {
	if len(data) > 128<<20 {
		return nil, ErrBackupSize
	}
	var in ImportResult
	if !utf8.Valid(data) || json.Unmarshal(data, &in) != nil || in.Version == "" || in.Decks == nil {
		return nil, ErrInvalidBackup
	}
	if in.Version != "1" && in.Version != "2" {
		return nil, ErrBackupVersion
	}
	legacy := in.Version == "1"
	if !legacy && (in.ExportedAt.IsZero() || (in.Scope != "deck" && in.Scope != "user") || (in.Scope == "deck" && len(in.Decks) != 1)) {
		return nil, ErrInvalidBackup
	}
	for i := range in.Decks {
		d := &in.Decks[i]
		if strings.TrimSpace(d.Name) == "" || strings.ContainsRune(d.Name+d.Description, 0) || !decks.ValidAppearance(d.Color, d.Icon) || !decks.ValidSettings(d.Topics, d.NewLimit, d.StudyZone) {
			return nil, ErrInvalidBackup
		}
		for j := range d.Notes {
			n := &d.Notes[j]
			if legacy && n.CardType == "" {
				n.CardType = "basic"
			}
			if (n.CardType != "basic" && n.CardType != "cloze") || len(n.Fields) == 0 {
				return nil, ErrInvalidBackup
			}
			if raw := n.Fields["orin_layout"]; raw != "" {
				if _, err := notes.ParseLayout(raw); err != nil || n.CardType != "basic" {
					return nil, ErrInvalidBackup
				}
			}
			for k, v := range n.Fields {
				if strings.ContainsRune(k, 0) || strings.ContainsRune(v, 0) {
					return nil, ErrInvalidBackup
				}
			}
			if legacy && len(n.Cards) == 0 {
				for _, template := range notes.GenerateCardTemplates(n.CardType, n.Fields) {
					n.Cards = append(n.Cards, CardExport{Template: template})
				}
			}
			for _, c := range n.Cards {
				if strings.ContainsRune(c.Template, 0) || c.Repetitions < 0 || c.Repetitions > math.MaxInt32 || c.Lapses < 0 || c.Lapses > math.MaxInt32 {
					return nil, ErrInvalidBackup
				}
				if !legacy && (c.Template == "" || c.DueAt.IsZero() || c.IntervalDays <= 0 || c.EaseFactor <= 0) {
					return nil, ErrInvalidBackup
				}
				for _, r := range c.Reviews {
					if r.Rating < 1 || r.Rating > 4 || r.ReviewedAt.IsZero() || r.IntervalDays <= 0 || r.EaseFactor <= 0 {
						return nil, ErrInvalidBackup
					}
				}
			}
		}
	}
	totals := count(in.Decks)
	if !legacy && totals != in.Totals {
		return nil, ErrInvalidBackup
	}
	in.Totals = totals
	return &in, nil
}
