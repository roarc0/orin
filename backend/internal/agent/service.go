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

var ErrInvalid = errors.New("Check the title, card count and source limits.")
var ErrChanged = errors.New("The provider changed. Refresh before sending your material.")
var ErrDraft = errors.New("Select distinct cards with a question and answer, and give the deck a title.")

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
	title := strings.TrimSpace(req.Title)
	if req.Endpoint != s.provider.endpoint || req.Model != s.provider.model {
		return nil, ErrChanged
	}
	if !validTitle(title) || req.Target < 1 || req.Target > 40 || utf8.RuneCountInString(req.Instructions) > 2000 ||
		strings.ContainsRune(req.Instructions, 0) || len(req.Documents) > 8 || req.SearchProvider != "" && len(req.Documents) > 0 {
		return nil, ErrInvalid
	}
	w := work{Instructions: strings.TrimSpace(req.Instructions)}
	total := (req.Target + batchSize - 1) / batchSize
	if req.SearchProvider != "" {
		if req.SearchProvider != s.provider.searchName() {
			return nil, ErrChanged
		}
		w.Search = req.SearchProvider
		total++
	}
	characters := 0
	for _, doc := range req.Documents {
		if doc == nil || strings.TrimSpace(doc.Name) == "" || strings.TrimSpace(doc.Text) == "" || strings.ContainsRune(doc.Text, 0) {
			return nil, ErrInvalid
		}
		characters += utf8.RuneCountInString(doc.Text)
		if characters > 240000 {
			return nil, ErrInvalid
		}
		w.Sections = append(w.Sections, split(doc)...)
	}
	total += int32(len(w.Sections))
	raw, err := json.Marshal(w)
	if err != nil {
		return nil, err
	}
	job, err := s.q.CreateAgentJob(ctx, db.CreateAgentJobParams{
		ID: xid.New().String(), UserID: uid, Title: title, Endpoint: req.Endpoint, Model: req.Model,
		Target: req.Target, Total: total, Step: w.next(), Work: raw,
	})
	if err == nil {
		s.wakeWorker()
	}
	return detail(job, err)
}

func detail(row db.AgentJob, err error) (*pb.Job, error) {
	if err != nil {
		return nil, err
	}
	var w work
	if err = json.Unmarshal(row.Work, &w); err != nil {
		return nil, err
	}
	return &pb.Job{Id: row.ID, Title: row.Title, Status: row.Status, Step: row.Step,
		Completed: row.Completed, Total: row.Total, Target: row.Target, Model: row.Model, Error: row.Error,
		DeckId: row.DeckID.String, CreatedAt: row.CreatedAt.Format(time.RFC3339), Sources: w.Sources, Cards: w.Cards}, nil
}

func (s *Service) List(ctx context.Context, uid int64) (*pb.ListJobsResponse, error) {
	rows, err := s.q.ListAgentJobs(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := &pb.ListJobsResponse{}
	for _, row := range rows {
		out.Jobs = append(out.Jobs, &pb.Job{Id: row.ID, Title: row.Title, Status: row.Status, Step: row.Step, Completed: row.Completed,
			Total: row.Total, Target: row.Target, Model: row.Model, Error: row.Error, DeckId: row.DeckID.String, CreatedAt: row.CreatedAt.Format(time.RFC3339)})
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
	row, err := s.q.RetryAgentJob(ctx, db.RetryAgentJobParams{ID: id, UserID: uid})
	if err == nil {
		s.wakeWorker()
	}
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
	title := strings.TrimSpace(req.Title)
	if j.Status != "ready" || !validTitle(title) || len(req.Cards) == 0 || len(req.Cards) > int(j.Target) {
		return nil, ErrDraft
	}
	var w work
	if err = json.Unmarshal(j.Work, &w); err != nil {
		return nil, err
	}
	deck, err := decks.NewService(q).CreateDeck(ctx, uid, title, "")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, card := range req.Cards {
		front, back := strings.TrimSpace(card.GetFront()), strings.TrimSpace(card.GetBack())
		if !validCard(front, back) || seen[normalize(front)] || card.Source < 0 || int(card.Source) > len(w.Sources) {
			return nil, ErrDraft
		}
		seen[normalize(front)] = true
		fields := map[string]string{"front": front, "back": back}
		if card.Source > 0 {
			src := w.Sources[card.Source-1]
			fields["source"] = src.Name
			if src.Url != "" {
				fields["source_url"] = src.Url
			}
		}
		if _, err = notes.CreateNoteTx(ctx, q, uid, deck.PublicID, "basic0000000000000000001", fields); err != nil {
			return nil, err
		}
	}
	err = q.PublishAgentJob(ctx, db.PublishAgentJobParams{ID: req.Id, UserID: uid, Title: title, DeckID: sql.NullString{String: deck.PublicID, Valid: true}})
	if err != nil {
		return nil, err
	}
	return &pb.PublishJobResponse{DeckId: deck.PublicID}, tx.Commit()
}
