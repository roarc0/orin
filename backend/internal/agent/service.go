package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/rs/xid"
)

var ErrQueue = errors.New("Three jobs are already running or queued. Wait for one to finish or cancel a job before starting another.")

// Serialize admission for this account, including approvals and retries.
func checkQueue(ctx context.Context, tx *sql.Tx, uid int64) error {
	var count int
	if err := tx.QueryRowContext(ctx, "SELECT 1 FROM users WHERE id=$1 FOR UPDATE", uid).Scan(&count); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM agent_jobs WHERE user_id=$1 AND status IN ('queued','running')", uid).Scan(&count); err != nil {
		return err
	}
	if count >= 3 {
		return ErrQueue
	}
	return nil
}

var ErrDuplicate = errors.New("This question already exists in the deck. Change the front or skip this proposal.")
var ErrStale = errors.New("This card changed or was removed. Check the deck before requesting a new edit.")
var ErrInvalid = errors.New("Check the request and source limits.")
var ErrChanged = errors.New("The provider changed. Refresh before sending your material.")
var ErrDraft = errors.New("Check the deck name and fill both sides of each card.")

type Service struct {
	conn     *sql.DB
	q        *db.Queries
	provider *Provider
	wake     chan struct{}
}

func New(conn *sql.DB, p *Provider) *Service {
	return &Service{conn: conn, q: db.New(conn), provider: p, wake: make(chan struct{}, 1)}
}

func (s *Service) Model(ctx context.Context, start bool) *pb.Model {
	return s.provider.Status(ctx, start)
}

func (s *Service) wakeWorker() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

func validTitle(title string) bool {
	return title != "" && utf8.RuneCountInString(title) <= 140 && !strings.ContainsRune(title, 0)
}

func (s *Service) Create(ctx context.Context, uid int64, req *pb.CreateJobRequest) (*pb.Job, error) {
	if req.Endpoint != s.provider.endpoint || req.Model != s.provider.model || req.SearchProvider != "" && req.SearchProvider != s.provider.searchName() {
		return nil, ErrChanged
	}
	if req.Layout != "" {
		if _, e := notes.ParseLayout(req.Layout); e != nil || req.Cloze || req.Audit {
			return nil, ErrInvalid
		}
	}
	if req.WeakOnly && !req.Audit {
		return nil, ErrInvalid
	}
	prompt := strings.TrimSpace(req.Prompt)
	if req.Difficulty != "" && req.Difficulty != "beginner" && req.Difficulty != "intermediate" && req.Difficulty != "advanced" || req.PlanFirst && (prompt == "" || req.ParentId != "") {
		return nil, ErrInvalid
	}
	if req.Audit {
		if req.PlanFirst || req.Cloze || req.AdditionsOnly || req.Destination == "" || req.ParentId != "" || req.SearchProvider != "" || len(req.Documents) > 0 {
			return nil, ErrInvalid
		}
		prompt = "Audit the deck for answer leaks, ambiguity, duplicates, outdated claims and missing concepts."
	}
	title := strings.TrimSpace(req.Title)
	w := work{Layout: req.Layout, WeakOnly: req.WeakOnly, PlanFirst: req.PlanFirst, Cloze: req.Cloze, Difficulty: req.Difficulty, AdditionsOnly: req.AdditionsOnly || req.Cloze || req.Layout != "", Instructions: strings.TrimSpace(req.Instructions), Search: req.SearchProvider, Destination: req.Destination}
	target := req.Target
	if prompt != "" {
		title = clip(prompt, 100)
		target = 0
		w.Planning = true
		w.Instructions = prompt
	}
	if !validTitle(title) || target < 0 || target > 100 || !w.Planning && target == 0 || utf8.RuneCountInString(w.Instructions) > 4000 || strings.ContainsRune(w.Instructions, 0) || len(req.Documents) > 8 || len(req.Documents) > 0 && w.Search != "" && !w.PlanFirst {
		return nil, ErrInvalid
	}
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = checkQueue(ctx, tx, uid); err != nil {
		return nil, err
	}
	q := s.q.WithTx(tx)
	if req.ParentId != "" {
		prev, err := q.LockAgentJob(ctx, db.LockAgentJobParams{ID: req.ParentId, UserID: uid})
		if err != nil {
			return nil, err
		}
		if prev.Endpoint != req.Endpoint || prev.Model != req.Model {
			return nil, ErrChanged
		}
		interrupted := (prev.Status == "failed" || prev.Status == "cancelled") && prev.Step == "Writing cards"
		if (prev.Status != "ready" && prev.Status != "published" && !interrupted) || !w.Planning || len(req.Previous) > int(prev.Target) || len(req.Documents) > 0 || w.Search != "" {
			return nil, ErrInvalid
		}
		var prior work
		if err = json.Unmarshal(prev.Work, &prior); err != nil {
			return nil, err
		}
		parent, err := detail(prev, nil)
		if err != nil {
			return nil, err
		}
		if parent.ReviewVersion != req.ReviewVersion {
			return nil, ErrVersion
		}
		if prev.Status == "published" && !prev.DeckID.Valid {
			return nil, ErrStale
		}
		w.Turns = prior.Turns
		w.Cloze, w.Difficulty, w.AdditionsOnly = prior.Cloze, prior.Difficulty, prior.AdditionsOnly
		w.Layout = prior.Layout
		w.FocusNote = prior.FocusNote
		w.LanguagePractice = prior.LanguagePractice
		w.Notice = prior.Notice
		w.Query = prior.Query
		if len(w.Turns) == 0 {
			w.Turns = []*pb.Turn{{Request: prev.Title, JobId: prev.ID}}
		}
		w.Destination = parent.Destination
		if prev.DeckID.Valid {
			w.Destination = prev.DeckID.String
		}
		w.Sources = prior.Sources
		for i, c := range parent.Cards {
			if c.Decision == "rejected" {
				w.Rejected = append(w.Rejected, clip(c.Front, 100))
				continue
			}
			if len(req.Previous) == len(parent.Cards) {
				if w.Layout != "" && len(req.Previous[i].GetFields()) > 0 {
					c.Fields = extraFields(w.Layout, req.Previous[i].GetFields())
				}
				c.Front, c.Back = strings.TrimSpace(req.Previous[i].GetFront()), strings.TrimSpace(req.Previous[i].GetBack())
				if !validCard(c.Front, c.Back) {
					return nil, ErrDraft
				}
			}
			w.PreviousNumbers = append(w.PreviousNumbers, i+1)
			w.Previous = append(w.Previous, c)
		}
	}
	if w.Destination != "" {
		d, err := q.GetDeckByPublicID(ctx, db.GetDeckByPublicIDParams{UserID: uid, PublicID: w.Destination})
		if err != nil {
			return nil, err
		}
		w.DestinationName, w.Description = d.Name, d.Description
		if req.Audit {
			title = "Audit · " + clip(d.Name, 85)
			w.Audit, w.Planning = true, false
			if err = w.snapshotDeck(ctx, q, uid); err != nil {
				return nil, err
			}
		} else {
			priority := []string{}
			if w.FocusNote != "" {
				priority = append(priority, w.FocusNote)
				w.Description = ""
			}
			for _, c := range w.Previous {
				if id := targetNote(c); id != "" {
					priority = append(priority, id)
				}
			}
			ids, _ := json.Marshal(priority)
			existing, err := q.AgentDeckNotes(ctx, db.AgentDeckNotesParams{UserID: uid, PublicID: w.Destination, Priority: ids})
			if err != nil {
				return nil, err
			}
			for _, n := range existing {
				if w.FocusNote != "" && n.PublicID != w.FocusNote {
					continue
				}
				if validCard(n.Front, n.Back) {
					w.Existing = append(w.Existing, &pb.DraftCard{NoteId: n.PublicID, Front: n.Front, Back: n.Back})
				}
			}
		}
	}
	if err = w.attach(ctx, q, uid, req.Documents); err != nil {
		return nil, err
	}
	id := xid.New().String()
	total := int32(len(w.Sections)) + (target+batchSize-1)/batchSize
	if w.Audit {
		total = int32((len(w.Existing) + batchSize - 1) / batchSize)
		target = int32(len(w.Existing)) + total
		w.Turns = []*pb.Turn{{Request: prompt, JobId: id}}
	}
	if w.Planning {
		total++
		w.Turns = append(w.Turns, &pb.Turn{Request: prompt, JobId: id})
	}
	if w.Search != "" {
		total++
	}
	raw, err := json.Marshal(w)
	if err != nil {
		return nil, err
	}
	job, err := q.CreateAgentJob(ctx, db.CreateAgentJobParams{ID: id, UserID: uid, Title: title, Endpoint: req.Endpoint, Model: req.Model,
		Target: target, Total: total, Step: w.next(), Work: raw, ParentID: sql.NullString{String: req.ParentId, Valid: req.ParentId != ""}})
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.wakeWorker()
	return detail(job, nil)
}

func detail(row db.AgentJob, err error) (*pb.Job, error) {
	if err != nil {
		return nil, err
	}
	var w work
	if err = json.Unmarshal(row.Work, &w); err != nil {
		return nil, err
	}
	j := &pb.Job{Layout: w.Layout, Outline: w.Outline, SearchProvider: w.Search, Cloze: w.Cloze, Difficulty: w.Difficulty, AdditionsOnly: w.AdditionsOnly, Id: row.ID, Title: row.Title, Status: row.Status, Step: row.Step,
		Completed: row.Completed, Total: row.Total, Target: row.Target, Model: row.Model, Error: row.Error,
		DeckId: row.DeckID.String, CreatedAt: row.CreatedAt.Format(time.RFC3339), Audit: w.Audit, Findings: w.Findings, Sources: w.Sources, Cards: w.Cards, Turns: w.Turns, Notice: w.Notice, Destination: w.Destination, DestinationName: w.DestinationName, Query: w.Query, Description: w.Description, SuggestedDescription: w.SuggestedDescription}
	var r review
	if err = json.Unmarshal(row.Review, &r); err != nil {
		return nil, err
	}
	r.overlay(j)
	return j, nil
}

func (s *Service) List(ctx context.Context, uid int64, query string) (*pb.ListJobsResponse, error) {
	if len(query) > 2000 || strings.ContainsRune(query, 0) {
		return nil, ErrInvalid
	}
	rows, err := s.q.ListAgentJobs(ctx, db.ListAgentJobsParams{UserID: uid, Search: strings.TrimSpace(query)})
	if err != nil {
		return nil, err
	}
	out := &pb.ListJobsResponse{}
	for _, row := range rows {
		pending := max(0, row.Drafted-row.Decided)
		if row.MissingDeck || row.Status == "published" {
			pending = 0
		}
		out.Jobs = append(out.Jobs, &pb.Job{Id: row.ID, Title: row.Title, Status: row.Status, Step: row.Step, Completed: row.Completed,
			Total: row.Total, Target: row.Target, Model: row.Model, Error: row.Error, DeckId: row.DeckID.String, CreatedAt: row.CreatedAt.Format(time.RFC3339),
			Destination: row.Destination, DestinationName: row.DestinationName, Pending: pending, Reviewed: row.Drafted > 0 && row.Drafted == row.Decided})
	}
	return out, nil
}

func (s *Service) Get(ctx context.Context, uid int64, id string) (*pb.Job, error) {
	return detail(s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: id, UserID: uid}))
}
func (s *Service) Cancel(ctx context.Context, uid int64, id string) (*pb.Job, error) {
	return detail(s.q.CancelAgentJob(ctx, db.CancelAgentJobParams{ID: id, UserID: uid}))
}
func (s *Service) Retry(ctx context.Context, uid int64, id string) (*pb.Job, error) {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = checkQueue(ctx, tx, uid); err != nil {
		return nil, err
	}
	row, err := s.q.WithTx(tx).RetryAgentJob(ctx, db.RetryAgentJobParams{ID: id, UserID: uid})
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.wakeWorker()
	return detail(row, err)
}
func (s *Service) Delete(ctx context.Context, uid int64, id string) error {
	n, err := s.q.DeleteAgentJob(ctx, db.DeleteAgentJobParams{ID: id, UserID: uid})
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Service) Publish(ctx context.Context, uid int64, req *pb.PublishJobRequest) (*pb.PublishJobResponse, error) {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	j, err := q.LockAgentJob(ctx, db.LockAgentJobParams{ID: req.Id, UserID: uid})
	if err != nil {
		return nil, err
	}
	if j.Status == "published" && j.DeckID.Valid {
		return &pb.PublishJobResponse{DeckId: j.DeckID.String}, nil
	}
	var decisions review
	if err = json.Unmarshal(j.Review, &decisions); err != nil {
		return nil, err
	}
	if decisions.Version != 0 {
		return nil, ErrVersion
	}
	title := strings.TrimSpace(req.Title)
	if j.Status != "ready" || !validTitle(title) || len(req.Cards) == 0 || len(req.Cards) > int(j.Target) {
		return nil, ErrDraft
	}
	var w work
	if err = json.Unmarshal(j.Work, &w); err != nil {
		return nil, err
	}
	deckID := w.Destination
	if deckID == "" {
		deck, err := decks.NewService(q).CreateDeck(ctx, uid, title, "", "", "")
		if err != nil {
			return nil, err
		}
		deckID = deck.PublicID
	} else {
		if err := tx.QueryRowContext(ctx, "SELECT name FROM decks WHERE NOT in_trash AND public_id=$1 AND user_id=$2 FOR UPDATE", deckID, uid).Scan(&title); err != nil {
			return nil, err
		}
	}
	seen := map[string]bool{}
	edits := map[string]*pb.DraftCard{}
	for _, c := range w.Cards {
		if c.NoteId != "" {
			edits[c.NoteId] = c
		}
	}
	for _, card := range req.Cards {
		front, back := strings.TrimSpace(card.GetFront()), strings.TrimSpace(card.GetBack())
		if !validCard(front, back) || seen[normalize(front)] || card.Source < 0 || int(card.Source) > len(w.Sources) {
			return nil, ErrDraft
		}
		seen[normalize(front)] = true
		kind, fields, e := cardFields(front, back, card, &w)
		if e != nil {
			return nil, e
		}
		if w.Destination != "" {
			if err := checkFront(ctx, q, uid, deckID, card.NoteId, front); err != nil {
				return nil, err
			}
		}
		if card.NoteId != "" {
			original := edits[card.NoteId]
			if w.AdditionsOnly || original == nil || w.Destination == "" {
				return nil, ErrDraft
			}
			delete(edits, card.NoteId)
			changes, _ := json.Marshal(fields)
			n, err := q.ApplyAgentEdit(ctx, db.ApplyAgentEditParams{UserID: uid, PublicID: deckID, PublicID_2: card.NoteId, OriginalFront: original.OriginalFront, OriginalBack: original.OriginalBack, Changes: changes})
			if err != nil {
				return nil, err
			}
			if n != 1 {
				return nil, ErrStale
			}
			continue
		}
		if _, err = notes.CreateNoteTx(ctx, q, uid, deckID, kind, fields); err != nil {
			return nil, err
		}
	}
	history, _ := json.Marshal(work{Turns: w.Turns, Notice: w.Notice, Query: w.Query})
	err = q.PublishAgentJob(ctx, db.PublishAgentJobParams{ID: req.Id, UserID: uid, Title: title, DeckID: sql.NullString{String: deckID, Valid: true}, Work: history})
	if err != nil {
		return nil, err
	}
	return &pb.PublishJobResponse{DeckId: deckID}, tx.Commit()
}
