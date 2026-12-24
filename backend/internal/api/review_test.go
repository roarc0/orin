package api

import (
	"testing"
	"time"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/reviews"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestLegacyAnkiPractice(t *testing.T) {
	row := dbsqlc.GetReviewCardsRow{
		Fields:       []byte(`{"anki_guid":"abc","field_1":"{{c1::One}} and {{c2::Two}}","front":""}`),
		CardTypeName: "basic", Template: "card_2", DueAt: time.Unix(7960132540033, 0),
	}
	card := reviewCardFromRow(row)
	if card.CardType != "cloze" || card.Template != "cloze_2" || card.DueAt != nil {
		t.Fatalf("unexpected card %v", card)
	}
	if _, err := protojson.Marshal(card); err != nil {
		t.Fatal(err)
	}
}

func TestReviewIntervals(t *testing.T) {
	for _, s := range []reviews.CardState{{EaseFactor: 2.5}, {EaseFactor: 2.3, Repetitions: 4, IntervalDays: 3.5, Lapses: 1}} {
		row := dbsqlc.GetReviewCardsRow{IsDue: true, IntervalDays: s.IntervalDays, EaseFactor: s.EaseFactor, Repetitions: int32(s.Repetitions), Lapses: int32(s.Lapses)}
		intervals := reviewCardFromRow(row).IntervalDays
		for rating := reviews.RatingAgain; rating <= reviews.RatingEasy; rating++ {
			want := reviews.Schedule(s, rating, time.Now()).IntervalDays
			if intervals[int32(rating)] != want {
				t.Fatalf("rating %d: want %v days, got %v", rating, want, intervals)
			}
		}
	}
}
