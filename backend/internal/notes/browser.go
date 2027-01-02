package notes

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	pb "github.com/roarc/orin/api/go/note/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var ErrBatch = errors.New("Check the selected notes and filters. Bulk edits must keep both sides and the same cloze numbers.")
var ErrConflict = errors.New("A note or deck changed. Refresh and check your selection. Nothing was changed.")

// Count matching fronts across this user's decks before applying the search filters.
// A row is one note, so a bulk action always includes all of its cloze siblings.
const browseSQL = `
WITH held AS MATERIALIZED (
 SELECT h.card_id FROM held_cards h JOIN decks d ON d.id=h.deck_id WHERE d.user_id=$1
), library AS (
 SELECT n.*, n.xmin::text AS revision, d.public_id AS deck,d.archived,
  CASE WHEN t.name='basic' AND n.fields ? 'anki_guid' AND coalesce(n.fields->>'front',n.fields->>'field_1') ~ '[{][{]c[0-9]+::'
     THEN 'cloze' ELSE t.name END AS kind,
  regexp_replace(coalesce(nullif(n.fields->>'front',''),n.fields->>'text',n.fields->>'field_1',''), '</?(b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<img src="data:image/[^"]+">|<span style="color: ?#[a-f0-9]{6};?">|</span>', '', 'gi') AS front,
  regexp_replace(coalesce(nullif(n.fields->>'back',''),n.fields->>'field_2',''), '</?(b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<img src="data:image/[^"]+">|<span style="color: ?#[a-f0-9]{6};?">|</span>', '', 'gi') AS back
 FROM notes n JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash JOIN card_types t ON t.id=n.card_type_id
 WHERE d.user_id=$1 AND n.trashed=($4='trash')
), grouped AS (
 SELECT *,count(*) OVER(PARTITION BY lower(trim(regexp_replace(front,'[[:space:][:punct:]]+',' ','g')))) AS copies
 FROM library
), hits AS (
 SELECT g.*,s.*
 FROM grouped g JOIN LATERAL (
  SELECT min(c.due_at) AS due_at, max(c.lapses) AS lapses, min(c.interval_days) AS days, min(c.ease_factor) AS ease,
         bool_or(c.last_reviewed_at IS NULL AND c.repetitions=0 AND c.lapses=0) AS fresh,
         count(*) AS cards,
         (array_agg(c.public_id ORDER BY c.lapses DESC,c.due_at,c.id))[1] AS hardest,
         bool_or(c.due_at<=now() AND c.id NOT IN (SELECT card_id FROM held)) AS eligible,
         bool_or(c.lapses >= $6 AND ($7::float8=0 OR c.interval_days <= $7)
           AND ($8::float8=0 OR c.ease_factor <= $8) AND ($9::timestamptz IS NULL OR c.due_at < $9)
           AND CASE $4 WHEN 'due' THEN NOT g.archived AND c.id NOT IN (SELECT card_id FROM held) AND NOT g.suspended AND c.due_at<=now()
             WHEN 'new' THEN NOT g.suspended AND c.last_reviewed_at IS NULL AND c.repetitions=0 AND c.lapses=0
             WHEN 'difficult' THEN NOT g.archived AND NOT g.suspended AND c.lapses>=2 ELSE true END) AS matches
  FROM cards c WHERE c.note_id=g.id AND NOT c.retired
 ) s ON s.matches
 WHERE ($2='' OR strpos(lower(g.front),lower($2))>0 OR strpos(lower(g.back),lower($2))>0)
 AND ($3='' OR g.deck=$3) AND ($5='' OR g.kind=$5)
 AND CASE $4 WHEN 'flagged' THEN g.flagged WHEN 'suspended' THEN g.suspended
  WHEN 'duplicates' THEN g.copies>1 ELSE true END
)
SELECT public_id,revision,deck,kind,fields,flagged,suspended,trashed,due_at,lapses,days,ease,copies,fresh,
 (eligible AND NOT archived AND NOT suspended AND NOT trashed),cards,hardest,count(*) OVER()
FROM hits
ORDER BY CASE WHEN $4='duplicates' THEN lower(trim(regexp_replace(front,'[[:space:][:punct:]]+',' ','g'))) END,
 CASE WHEN $4='difficult' THEN lapses END DESC, due_at,id LIMIT 40 OFFSET $10`

func (s *Service) Browse(ctx context.Context, uid int64, r *pb.BrowseRequest) (*pb.BrowseResponse, error) {
	if !slices.Contains([]string{"", "due", "new", "flagged", "suspended", "difficult", "duplicates", "trash"}, r.Filter) ||
		!slices.Contains([]string{"", "basic", "cloze"}, r.Kind) || r.Offset < 0 || r.MinLapses < 0 || len(r.Query) > 2000 ||
		strings.ContainsRune(r.Query, 0) || r.MaxInterval < 0 || r.MaxEase < 0 || math.IsNaN(r.MaxEase+r.MaxInterval) || math.IsInf(r.MaxEase+r.MaxInterval, 0) {
		return nil, ErrBatch
	}
	var cutoff *time.Time
	if r.DueBefore != nil {
		if !r.DueBefore.IsValid() {
			return nil, ErrBatch
		}
		t := r.DueBefore.AsTime()
		cutoff = &t
	}
	rows, err := s.db.QueryContext(ctx, browseSQL, uid, strings.TrimSpace(r.Query), r.DeckId, r.Filter, r.Kind, r.MinLapses, r.MaxInterval, r.MaxEase, cutoff, r.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &pb.BrowseResponse{}
	for rows.Next() {
		var raw []byte
		var due time.Time
		n := &pb.Note{}
		h := &pb.NoteHit{Note: n}
		if err = rows.Scan(&n.Id, &n.Revision, &n.DeckId, &n.CardTypeId, &raw, &n.Flagged, &n.Suspended, &n.Trashed, &due, &h.Lapses, &h.IntervalDays, &h.Ease, &h.Copies, &h.IsNew, &h.Due, &h.Cards, &h.HardestCardId, &out.Total); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &n.Fields); err != nil {
			return nil, err
		}
		if t := timestamppb.New(due); t.IsValid() {
			h.DueAt = t
		}
		out.Hits = append(out.Hits, h)
	}
	return out, rows.Err()
}

func (s *Service) Batch(ctx context.Context, uid int64, changes []*pb.NoteChange) (*pb.BatchResponse, error) {
	if len(changes) < 1 || len(changes) > 40 {
		return nil, ErrBatch
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	slices.SortFunc(changes, func(a, b *pb.NoteChange) int { return strings.Compare(a.GetId(), b.GetId()) })
	out := &pb.BatchResponse{}
	for i, c := range changes {
		if c == nil || c.Revision == "" || i > 0 && changes[i-1].Id == c.Id {
			return nil, ErrBatch
		}
		undo, err := changeNote(ctx, tx, uid, c)
		if err != nil {
			return nil, err
		}
		out.Undo = append(out.Undo, undo)
	}
	return out, tx.Commit()
}

func changeNote(ctx context.Context, tx *sql.Tx, uid int64, c *pb.NoteChange) (*pb.NoteChange, error) {
	var raw []byte
	var kind, deck string
	var flagged, suspended, trashed bool
	err := tx.QueryRowContext(ctx, `SELECT n.fields,t.name,d.public_id,n.flagged,n.suspended,n.trashed
 FROM notes n JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash JOIN card_types t ON t.id=n.card_type_id
 WHERE n.public_id=$1 AND d.user_id=$2 AND n.xmin::text=$3 FOR UPDATE OF n`, c.Id, uid, c.Revision).Scan(&raw, &kind, &deck, &flagged, &suspended, &trashed)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrConflict
	}
	if err != nil {
		return nil, err
	}
	undo := &pb.NoteChange{Id: c.Id, DeckId: &deck, Flagged: &flagged, Suspended: &suspended, Trashed: &trashed}
	if c.Front != nil || c.Back != nil {
		var f map[string]string
		if err = json.Unmarshal(raw, &f); err != nil {
			return nil, err
		}
		kind = CardType(kind, f)
		frontKey, backKey := "front", "back"
		if kind == "cloze" && f["text"] != "" {
			frontKey = "text"
		} else if f["front"] == "" && f["field_1"] != "" {
			frontKey = "field_1"
		}
		if f["back"] == "" && f["field_2"] != "" {
			backKey = "field_2"
		}
		front, back := f[frontKey], f[backKey]
		if c.Front != nil {
			if Plain(*c.Front) == "" || strings.ContainsRune(*c.Front, 0) {
				return nil, ErrBatch
			}
			if kind == "cloze" && (validateFields(kind, map[string]string{"text": *c.Front}) != nil || !slices.Equal(clozeTemplates(front), clozeTemplates(*c.Front))) {
				return nil, ErrBatch
			}
			if kind == "basic" && clozeRe.MatchString(*c.Front) {
				return nil, ErrBatch
			}
			undo.Front = &front
			if x, ok := f["field_1"]; ok && x == front {
				f["field_1"] = *c.Front
			}
			f[frontKey] = *c.Front
		}
		if c.Back != nil {
			if kind == "basic" && Plain(*c.Back) == "" || strings.ContainsRune(*c.Back, 0) {
				return nil, ErrBatch
			}
			undo.Back = &back
			if x, ok := f["field_2"]; ok && x == back {
				f["field_2"] = *c.Back
			}
			f[backKey] = *c.Back
		}
		raw, err = json.Marshal(f)
		if err != nil {
			return nil, err
		}
	}
	if (c.Front != nil || c.Back != nil) && c.Flagged == nil && c.Suspended == nil {
		if err = dbsqlc.New(tx).ResumePausedNote(ctx, dbsqlc.ResumePausedNoteParams{UserID: uid, PublicID: c.Id}); err != nil {
			return nil, err
		}
	}
	dest := deck
	if c.DeckId != nil {
		dest = *c.DeckId
	}
	err = tx.QueryRowContext(ctx, `UPDATE notes n SET deck_id=d.id,fields=$4,flagged=coalesce($5,n.flagged),
 suspended=coalesce($6,n.suspended),trashed=coalesce($7,n.trashed),updated_at=now()
 FROM decks d WHERE NOT d.in_trash AND n.public_id=$1 AND d.user_id=$2 AND d.public_id=$3 RETURNING n.xmin::text`,
		c.Id, uid, dest, raw, c.Flagged, c.Suspended, c.Trashed).Scan(&undo.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrConflict
	}
	return undo, err
}
