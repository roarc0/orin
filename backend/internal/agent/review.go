package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
)

var ErrVersion = errors.New("This proposal changed in another tab. Refresh and check your choices.")
var ErrStudied = errors.New("This card has been studied or flagged. Manage it in the deck to avoid losing your progress.")
var ErrDescription = errors.New("The deck description changed. Start a follow-up to use the latest description.")

// The model can only append to work.Cards. The server owns the note links and
// before-images, keyed by stable one-based proposal number.
type review struct {
	Version                 int32
	Deck, Name, Description string
	Count                   int
	Decisions               map[int32]decision
}

type decision struct {
	Fields               map[string]string
	Front, Back, Applied string
	Original             json.RawMessage
	AppliedRevision      string
}

func (r *review) overlay(j *pb.Job) {
	j.ReviewVersion = r.Version
	if r.Deck != "" {
		j.Destination, j.DestinationName, j.Description = r.Deck, r.Name, r.Description
	}
	for number, d := range r.Decisions {
		if number < 1 || int(number) > len(j.Cards) {
			continue
		}
		c := j.Cards[number-1]
		c.Front, c.Back, c.AppliedNoteId = d.Front, d.Back, d.Applied
		if d.Fields != nil {
			c.Fields = d.Fields
		}
		c.Decision = "rejected"
		if d.Applied != "" {
			c.Decision = "approved"
		}
	}
	j.Reviewed = len(j.Cards) > 0 && len(j.Cards) == len(r.Decisions)
	j.Pending = int32(len(j.Cards) - len(r.Decisions))
}

func (s *Service) Review(ctx context.Context, uid int64, req *pb.ReviewJobRequest) (*pb.Job, error) {
	if len(req.Changes) > 100 || len(req.Changes) == 0 && req.Description == nil {
		return nil, ErrDraft
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	row, err := q.LockAgentJob(ctx, db.LockAgentJobParams{ID: req.Id, UserID: uid})
	if err != nil {
		return nil, err
	}
	var r review
	if err = json.Unmarshal(row.Review, &r); err != nil {
		return nil, err
	}
	if r.Version != req.ReviewVersion {
		return nil, ErrVersion
	}
	if row.Status == "published" {
		return nil, ErrDraft
	}
	var w work
	if err = json.Unmarshal(row.Work, &w); err != nil {
		return nil, err
	}
	if r.Decisions == nil {
		r.Decisions = make(map[int32]decision)
	}
	seen := make(map[int32]bool)
	needsDeck := false
	for _, c := range req.Changes {
		if c == nil || c.Number < 1 || int(c.Number) > len(w.Cards) || seen[c.Number] {
			return nil, ErrDraft
		}
		seen[c.Number] = true
		needsDeck = needsDeck || c.Approve
	}
	if r.Deck == "" {
		r.Deck, r.Description = w.Destination, w.Description
	}
	description := strings.TrimSpace(req.GetDescription())
	if utf8.RuneCountInString(description) > 500 || strings.ContainsRune(description, 0) {
		return nil, ErrDraft
	}
	if r.Deck != "" {
		var current string
		err = tx.QueryRowContext(ctx, "SELECT name,description FROM decks WHERE NOT in_trash AND public_id=$1 AND user_id=$2 FOR UPDATE", r.Deck, uid).Scan(&r.Name, &current)
		if err != nil {
			return nil, err
		}
		if req.Description != nil && current != description {
			if current != r.Description {
				return nil, ErrDescription
			}
			if _, err = tx.ExecContext(ctx, "UPDATE decks SET description=$1,updated_at=NOW() WHERE public_id=$2 AND user_id=$3", description, r.Deck, uid); err != nil {
				return nil, err
			}
			current = description
		}
		r.Description = current
	} else if needsDeck {
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = row.Title
		}
		if !validTitle(title) {
			return nil, ErrDraft
		}
		if req.Description == nil {
			description = w.SuggestedDescription
		}
		deck, err := decks.NewService(q).CreateDeck(ctx, uid, title, description, "", "")
		if err != nil {
			return nil, err
		}
		r.Deck, r.Name, r.Description = deck.PublicID, deck.Name, deck.Description
		// Earlier versions and unapproved branches of this conversation must
		// use the same deck, even if the first approval was on a follow-up.
		root := row.ID
		if len(w.Turns) > 0 {
			root = w.Turns[0].JobId
		}
		_, err = tx.ExecContext(ctx, `UPDATE agent_jobs SET deck_id=$1, review=review || jsonb_build_object(
			'Deck',$1::text,'Name',$2::text,'Description',$3::text,'Version',COALESCE((review->>'Version')::int,0)+1)
			WHERE user_id=$4 AND id<>$5 AND deck_id IS NULL AND status<>'published'
			AND (id=$6 OR work->'Turns'->0->>'job_id'=$6)
			AND COALESCE(work->>'Destination','')='' AND COALESCE(review->>'Deck','')=''`,
			r.Deck, r.Name, r.Description, uid, row.ID, root)
		if err != nil {
			return nil, err
		}
	} else if req.Description != nil {
		return nil, ErrDraft
	}

	for _, change := range req.Changes {
		card := w.Cards[change.Number-1]
		d, ok := r.Decisions[change.Number]
		if !ok {
			d = decision{Front: card.Front, Back: card.Back}
		}
		old := d.Fields
		if old == nil {
			old = card.Fields
		}
		values := old
		if w.Layout != "" && len(change.Fields) > 0 {
			values = extraFields(w.Layout, change.Fields)
			for k, v := range change.Fields {
				if strings.TrimSpace(v) == "" && strings.HasPrefix(k, "x") {
					continue
				}
				if values[k] != strings.TrimSpace(v) {
					return nil, ErrDraft
				}
			}
		}
		d.Fields = values
		if change.Approve {
			front, back := strings.TrimSpace(change.Front), strings.TrimSpace(change.Back)
			if !validCard(front, back) {
				return nil, ErrDraft
			}
			if d.Applied != "" && d.Front == front && d.Back == back && maps.Equal(old, values) {
				continue
			}
			note := d.Applied
			if note == "" {
				note = card.NoteId
			}
			if err = checkFront(ctx, q, uid, r.Deck, note, front); err != nil {
				return nil, err
			}
			kind, fields, e := cardFields(front, back, &pb.DraftCard{Source: card.Source, Fields: values}, &w)
			if e != nil {
				return nil, e
			}
			if note == "" {
				n, err := notes.CreateNoteTx(ctx, q, uid, r.Deck, kind, fields)
				if err != nil {
					return nil, err
				}
				d.Applied = n.PublicID
			} else {
				currentFront, currentBack := d.Front, d.Back
				if d.Applied == "" {
					currentFront, currentBack = card.OriginalFront, card.OriginalBack
					err = tx.QueryRowContext(ctx, `SELECT n.fields FROM notes n JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
      WHERE NOT n.trashed AND n.public_id=$1 AND d.public_id=$2 AND d.user_id=$3 FOR UPDATE OF n`, note, r.Deck, uid).Scan(&d.Original)
					if errors.Is(err, sql.ErrNoRows) {
						return nil, ErrStale
					}
					if err != nil {
						return nil, err
					}
				}
				if d.AppliedRevision != "" {
					var same bool
					if err = tx.QueryRowContext(ctx, "SELECT encode(sha256(convert_to(fields::text,'UTF8')),'hex')=$2 FROM notes WHERE public_id=$1 FOR UPDATE", note, d.AppliedRevision).Scan(&same); err != nil || !same {
						return nil, ErrStale
					}
				}
				raw, _ := json.Marshal(fields)
				n, err := q.ApplyAgentEdit(ctx, db.ApplyAgentEditParams{UserID: uid, PublicID: r.Deck, PublicID_2: note, OriginalFront: currentFront, OriginalBack: currentBack, Changes: raw})
				if err != nil {
					return nil, err
				}
				if n != 1 {
					return nil, ErrStale
				}
				if err = q.ResumePausedNote(ctx, db.ResumePausedNoteParams{UserID: uid, PublicID: note}); err != nil {
					return nil, err
				}
				d.Applied = note
			}
			if err = tx.QueryRowContext(ctx, "SELECT encode(sha256(convert_to(fields::text,'UTF8')),'hex') FROM notes WHERE public_id=$1", d.Applied).Scan(&d.AppliedRevision); err != nil {
				return nil, err
			}
			d.Front, d.Back = front, back
		} else if d.Applied != "" {
			if err = undoDecision(ctx, tx, q, uid, r.Deck, card, d); err != nil {
				return nil, err
			}
			d.Applied, d.Original, d.AppliedRevision = "", nil, ""
		}
		if !change.Approve {
			if front, back := strings.TrimSpace(change.Front), strings.TrimSpace(change.Back); validCard(front, back) {
				d.Front, d.Back = front, back
			}
		}
		r.Decisions[change.Number] = d
	}
	r.Version++
	r.Count = len(r.Decisions)
	raw, err := json.Marshal(r)
	if err != nil {
		return nil, err
	}
	result, err := detail(q.SaveAgentReview(ctx, db.SaveAgentReviewParams{ID: row.ID, UserID: uid, Review: raw, DeckID: sql.NullString{String: r.Deck, Valid: r.Deck != ""}}))
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}

func checkFront(ctx context.Context, q *db.Queries, uid int64, deck, note, front string) error {
	exists, err := q.AgentFrontExists(ctx, db.AgentFrontExistsParams{UserID: uid, PublicID: deck, PublicID_2: note, Front: front})
	if err != nil {
		return err
	}
	if exists {
		return ErrDuplicate
	}
	return nil
}

func undoDecision(ctx context.Context, tx *sql.Tx, q *db.Queries, uid int64, deck string, card *pb.DraftCard, d decision) error {
	var id int64
	var flagged bool
	err := tx.QueryRowContext(ctx, `SELECT n.id,n.flagged FROM notes n JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
 WHERE NOT n.trashed AND n.public_id=$1 AND d.public_id=$2 AND d.user_id=$3 AND coalesce(n.fields->>'text',n.fields->>'front')=$4 AND n.fields->>'back'=$5 AND ($6='' OR encode(sha256(convert_to(n.fields::text,'UTF8')),'hex')=$6) FOR UPDATE OF n`,
		d.Applied, deck, uid, d.Front, d.Back, d.AppliedRevision).Scan(&id, &flagged)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrStale
	}
	if err != nil {
		return err
	}
	if card.NoteId != "" {
		if len(d.Original) == 0 || card.NoteId != d.Applied {
			return ErrStale
		}
		if normalize(card.OriginalFront) != normalize(d.Front) {
			if err = checkFront(ctx, q, uid, deck, d.Applied, card.OriginalFront); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE notes SET fields=$2,updated_at=NOW() WHERE id=$1", id, d.Original)
		return err
	}
	// Lock the scheduled card before checking for concurrent study activity.
	if _, err = tx.ExecContext(ctx, "SELECT id FROM cards WHERE note_id=$1 FOR UPDATE", id); err != nil {
		return err
	}
	var studied bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM cards c LEFT JOIN review_logs l ON l.card_id=c.id
 WHERE c.note_id=$1 AND (l.id IS NOT NULL OR c.last_reviewed_at IS NOT NULL))`, id).Scan(&studied)
	if err != nil {
		return err
	}
	if flagged || studied {
		return ErrStudied
	}
	return q.DeleteNote(ctx, db.DeleteNoteParams{PublicID: d.Applied, UserID: uid})
}
