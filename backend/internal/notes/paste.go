package notes

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/note/v1"
)

var ErrPaste = errors.New("Paste up to 200 rows and 256 KiB of text.")

// An empty selection previews the same checks that run again inside the save transaction.
func (s *Service) Paste(ctx context.Context, uid int64, req *pb.PasteNotesRequest) (*pb.PasteNotesResponse, error) {
	if len(req.Text) > 256<<10 || len(req.Lines) > 200 || strings.ContainsRune(req.Text, 0) {
		return nil, ErrPaste
	}
	selected := map[int32]bool{}
	for _, line := range req.Lines {
		selected[line] = true
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: len(selected) == 0})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	lookup := "SELECT id FROM decks WHERE NOT in_trash AND public_id=$1 AND user_id=$2 AND NOT archived"
	if len(selected) > 0 {
		lookup += " FOR UPDATE"
	}
	var deck int64
	if err = tx.QueryRowContext(ctx, lookup, req.DeckId, uid).Scan(&deck); errors.Is(err, sql.ErrNoRows) {
		return nil, ErrConflict
	} else if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT coalesce(nullif(fields->>'front',''),fields->>'text',fields->>'field_1','') FROM notes WHERE deck_id=$1 AND NOT trashed`, deck)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]string{}
	for rows.Next() {
		var front string
		if err = rows.Scan(&front); err != nil {
			return nil, err
		}
		seen[PromptKey(front)] = "In deck"
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	out := &pb.PasteNotesResponse{}
	q := s.q.WithTx(tx)
	lines := strings.Split(strings.ReplaceAll(req.Text, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if len(out.Rows) >= 200 {
			return nil, ErrPaste
		}
		a, b, ok := strings.Cut(line, "\t")
		row := &pb.PasteRow{Line: int32(i + 1), Front: strings.TrimSpace(a), Back: strings.TrimSpace(b)}
		key := PromptKey(row.Front)
		switch {
		case !ok:
			row.Issue = "Missing tab"
		case strings.Contains(b, "\t"):
			row.Issue = "Extra column"
		case key == "" || Plain(row.Back) == "":
			row.Issue = "Missing side"
		case strings.Contains(row.Front, "{{c"):
			row.Issue = "Use cloze editor"
		case utf8.RuneCountInString(row.Front) > 2000 || utf8.RuneCountInString(row.Back) > 10000:
			row.Issue = "Too long"
		case seen[key] != "":
			row.Issue = seen[key]
		default:
			seen[key] = "Repeated here"
			if selected[row.Line] {
				if _, err = CreateNoteTx(ctx, q, uid, req.DeckId, "basic0000000000000000001", map[string]string{"front": row.Front, "back": row.Back}); err != nil {
					return nil, err
				}
				out.Saved++
			} else if len(selected) > 0 {
				row.Issue = "Check again"
			}
		}
		out.Rows = append(out.Rows, row)
	}
	if len(out.Rows) == 0 {
		return nil, ErrPaste
	}
	return out, tx.Commit()
}
