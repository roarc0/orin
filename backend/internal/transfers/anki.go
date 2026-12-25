package transfers

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	pb "github.com/roarc/orin/api/go/transfer/v1"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

func promptKey(text string) string {
	// Different picture or sound prompts must not collapse to the same placeholder.
	if notes.HasMedia(text) {
		return text
	}
	return strings.Join(strings.Fields(strings.ToLower(notes.Plain(text))), " ")
}

func (s *Service) PreviewAnki(ctx context.Context, uid int64, data []byte, destination string) (*pb.PreviewRestoreResponse, error) {
	in, err := exporters.ImportAnkiAPKG(data)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	return inspectAnki(ctx, tx, uid, in, destination, false)
}

func inspectAnki(ctx context.Context, tx *sql.Tx, uid int64, in *exporters.ImportResult, destination string, skip bool) (*pb.PreviewRestoreResponse, error) {
	if destination != "" {
		var id int64
		if err := tx.QueryRowContext(ctx, "SELECT id FROM decks WHERE public_id=$1 AND user_id=$2 AND NOT archived", destination, uid).Scan(&id); err != nil {
			return nil, err
		}
	}
	rows, err := tx.QueryContext(ctx, `SELECT coalesce(nullif(n.fields->>'front',''),n.fields->>'text',n.fields->>'field_1','')
 FROM notes n JOIN decks d ON n.deck_id=d.id WHERE d.user_id=$1 AND NOT n.trashed AND ($2='' OR d.public_id=$2)`, uid, destination)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var front string
		if err = rows.Scan(&front); err != nil {
			return nil, err
		}
		seen[promptKey(front)] = true
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	out := &pb.PreviewRestoreResponse{}
	for i, d := range in.Decks {
		out.DeckNames = append(out.DeckNames, d.Name)
		keep := d.Notes[:0]
		for _, n := range d.Notes {
			front := n.Fields["front"]
			if n.CardType == "cloze" {
				front = n.Fields["text"]
			}
			back := n.Fields["back"]
			key := promptKey(front)
			out.Notes++
			out.Cards += int32(max(1, len(n.Cards)))
			if len(out.Samples) < 4 {
				brief := []rune(notes.Plain(front))
				out.Samples = append(out.Samples, string(brief[:min(len(brief), 160)]))
			}
			for _, side := range []string{front, back} {
				out.Images += int32(len(notes.ImageTag.FindAllStringIndex(side, -1)))
				out.Audio += int32(len(notes.AudioTag.FindAllStringIndex(side, -1)))
				out.Unavailable += int32(strings.Count(side, "[media unavailable]"))
			}
			custom := n.CardType == "basic" && (len(n.Cards) > 1 || front == "" || back == "")
			for k := range n.Fields {
				switch k {
				case "front", "text", "back", "extra", "anki_model", "anki_guid", "anki_tags":
				default:
					custom = true
				}
			}
			if custom {
				out.Custom++
			}
			if key != "" && seen[key] {
				out.Duplicates++
				if skip {
					continue
				}
			}
			seen[key] = true
			keep = append(keep, n)
		}
		in.Decks[i].Notes = keep
	}
	if out.Notes == 0 {
		return nil, errors.New("empty Anki package")
	}
	return out, nil
}
