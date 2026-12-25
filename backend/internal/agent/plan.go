package agent

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/notes"
)

// Split the requested count evenly across the approved topics, then bound each model call.
type batchPlan struct {
	Topic string
	End   int
}

func batchesFor(target int, outline []string) []batchPlan {
	if len(outline) == 0 {
		outline = []string{""}
	}
	var batches []batchPlan
	for i, topic := range outline {
		end := (i + 1) * target / len(outline)
		for n := i * target / len(outline); n < end; n += batchSize {
			batches = append(batches, batchPlan{topic, min(end, n+batchSize)})
		}
	}
	return batches
}

func (s *Service) ApprovePlan(ctx context.Context, uid int64, req *pb.ApprovePlanRequest) (*pb.Job, error) {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if err = checkQueue(ctx, tx, uid); err != nil {
		return nil, err
	}
	q := s.q.WithTx(tx)
	row, err := q.LockAgentJob(ctx, db.LockAgentJobParams{ID: req.Id, UserID: uid})
	if err != nil {
		return nil, err
	}
	if row.Status != "planned" {
		return nil, ErrVersion
	}
	var w work
	if err = json.Unmarshal(row.Work, &w); err != nil {
		return nil, err
	}
	if row.Model != s.provider.model || row.Endpoint != s.provider.endpoint {
		return nil, ErrChanged
	}
	if len(req.Outline) == 0 || len(req.Outline) > min(12, int(row.Target)) {
		return nil, ErrInvalid
	}
	for i, item := range req.Outline {
		if strings.TrimSpace(item) == "" || clip(item, 200) != strings.TrimSpace(item) {
			return nil, ErrInvalid
		}
		req.Outline[i] = strings.TrimSpace(item)
	}
	query := strings.TrimSpace(req.Query)
	if query != "" && (w.Search == "" || w.Search != s.provider.searchName() || utf8.RuneCountInString(query) > 100 || len(strings.Fields(query)) > 10 || strings.ContainsAny(query, "@\x00\n")) {
		return nil, ErrInvalid
	}
	w.Outline = req.Outline
	w.AdditionsOnly = w.AdditionsOnly || req.AdditionsOnly
	w.Query = query
	if query == "" {
		w.Search = ""
	}
	total := int(row.Completed) + len(w.Sections) + len(batchesFor(int(row.Target), w.Outline))
	if w.Search != "" {
		total++
	}
	raw, err := json.Marshal(w)
	if err != nil {
		return nil, err
	}
	_, err = tx.ExecContext(ctx, "UPDATE agent_jobs SET work=$1,step=$2,status='queued',total=$3,updated_at=now() WHERE id=$4 AND user_id=$5", raw, w.next(), total, row.ID, uid)
	if err != nil {
		return nil, err
	}
	job, err := detail(q.GetAgentJob(ctx, db.GetAgentJobParams{ID: req.Id, UserID: uid}))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	s.wakeWorker()
	return job, nil
}

func cardFields(front, back string, card *pb.DraftCard, w *work) (string, map[string]string, error) {
	source := card.Source
	fields := map[string]string{"back": back}
	if w.Layout != "" {
		fields["orin_layout"] = w.Layout
		l, _ := notes.ParseLayout(w.Layout)
		values := extraFields(w.Layout, card.Fields)
		for _, f := range l.Fields {
			if strings.HasPrefix(f.Key, "x") {
				fields[f.Key] = values[f.Key]
			}
		}
	}
	kind := "basic0000000000000000001"
	if w.Cloze {
		if !notes.SingleCloze(front) {
			return "", nil, ErrDraft
		}
		fields["text"] = front
		kind = "cloze0000000000000000001"
	} else {
		if strings.Contains(front, "{{c") {
			return "", nil, ErrDraft
		}
		fields["front"] = front
	}
	if source > 0 && int(source) <= len(w.Sources) {
		src := w.Sources[source-1]
		fields["source"] = src.Name
		if src.Url != "" {
			fields["source_url"] = src.Url
			fields["source_excerpt"] = src.Summary
		} else if src.Passage != "" {
			fields["source_excerpt"] = src.Passage
		}
	}
	return kind, fields, nil
}
