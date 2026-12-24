package api

import (
	"testing"
	"time"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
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
