package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"github.com/rs/zerolog/log"
)

const batchSize = 8

type section struct{ Name, Text string }
type work struct {
	Instructions string
	Search       string
	Sections     []section
	Sources      []*pb.Source
	Cards        []*pb.DraftCard
}

func clip(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\x00", ""))
	if utf8.RuneCountInString(s) > n {
		return string([]rune(s)[:n])
	}
	return s
}

func split(doc *pb.Document) []section {
	name := clip(doc.Name, 120)
	text := []rune(strings.TrimSpace(doc.Text))
	var parts []section
	for len(text) > 0 {
		end := min(len(text), 8000)
		if end < len(text) {
			for i := end - 1; i >= 6000; i-- {
				if text[i] == '\n' || text[i] == ' ' {
					end = i + 1
					break
				}
			}
		}
		if body := strings.TrimSpace(string(text[:end])); body != "" {
			parts = append(parts, section{Name: name, Text: body})
		}
		text = text[end:]
	}
	if len(parts) > 1 {
		for i := range parts {
			parts[i].Name = fmt.Sprintf("%s · %d/%d", name, i+1, len(parts))
		}
	}
	return parts
}

func (w *work) next() string {
	if w.Search != "" {
		return "Searching the web"
	}
	if len(w.Sections) > 0 {
		return "Summarizing " + w.Sections[0].Name
	}
	return "Writing cards"
}

func (s *Service) Run(ctx context.Context) {
	for ctx.Err() == nil {
		j, err := s.q.ClaimAgentJob(ctx, xid.New().String())
		if err == nil {
			s.runStep(ctx, j)
			continue
		}
		if err != sql.ErrNoRows && ctx.Err() == nil {
			log.Warn().Msg("could not claim agent job")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		case <-s.wake:
		}
	}
}

// One step per lease. A stopped server loses its lease, and late responses cannot
// overwrite a cancel, deletion or a step claimed by another worker.
func (s *Service) runStep(parent context.Context, j db.AgentJob) {
	ctx, cancel := context.WithTimeout(parent, 6*time.Minute)
	defer cancel()
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := s.q.HeartbeatAgentJob(ctx, db.HeartbeatAgentJobParams{ID: j.ID, Claim: j.Claim})
				if err != nil || n != 1 {
					cancel()
					return
				}
			}
		}
	}()
	var w work
	save := db.SaveAgentStepParams{ID: j.ID, Claim: j.Claim, Status: "failed", Step: j.Step, Completed: j.Completed, Work: j.Work}
	switch {
	case json.Unmarshal(j.Work, &w) != nil:
		save.Error = "Cannot read this job. Start a new draft."
	case j.Endpoint != s.provider.endpoint || j.Model != s.provider.model:
		save.Error = "The selected provider changed. Restore the original connection to resume."
	default:
		if err := s.advance(ctx, j, &w); err != nil {
			save.Error = err.Error()
		} else {
			save.Completed++
			save.Status = "queued"
			save.Step = w.next()
			if save.Completed == j.Total || len(w.Cards) >= int(j.Target) {
				save.Status = "ready"
				save.Step = "Ready to review"
				save.Completed = j.Total
				w.Instructions = ""
			}
			save.Work, _ = json.Marshal(w)
		}
	}
	if parent.Err() != nil {
		return
	}
	if _, err := s.q.SaveAgentStep(parent, save); err != nil {
		log.Warn().Msg("could not save agent checkpoint")
	}
}

func (s *Service) advance(ctx context.Context, j db.AgentJob, w *work) error {
	p := s.provider
	if w.Search != "" {
		if p.searchName() != w.Search {
			return errors.New("Search provider changed. Start a new search.")
		}
		sources, err := p.search(ctx, j.Title)
		if err != nil {
			return err
		}
		w.Sources = sources
		w.Search = ""
		return nil
	}
	input := map[string]any{"topic": j.Title, "instructions": w.Instructions}
	if len(w.Sections) > 0 {
		part := w.Sections[0]
		input["excerpt"] = part.Text
		var result struct{ Summary string }
		err := p.generate(ctx, `Extract the key facts relevant to the study goal from this excerpt. Keep specific names, numbers, definitions and examples. Use the excerpt language unless instructed otherwise. Return {"summary":"concise study notes up to 1200 characters"}.`, input, &result)
		if err != nil {
			return err
		}
		summary := clip(result.Summary, 1500)
		if summary == "" {
			return errors.New("Empty summary. Retry this section.")
		}
		w.Sources = append(w.Sources, &pb.Source{Name: part.Name, Summary: summary})
		w.Sections = w.Sections[1:]
		return nil
	}
	seen := map[string]bool{}
	var avoid []string
	for _, c := range w.Cards {
		seen[normalize(c.Front)] = true
		avoid = append(avoid, clip(c.Front, 100))
	}
	input["already_covered"] = avoid
	n := min(batchSize, int(j.Target)-len(w.Cards))
	input["count"] = n
	sources := map[int]string{}
	if count := len(w.Sources); count > 0 {
		// Distribute long documents across batches and cap each context.
		batches := (int(j.Target) + batchSize - 1) / batchSize
		batch := batches - int(j.Total-j.Completed)
		start, end := 0, count
		if count > batches && w.Sources[0].Url == "" {
			start, end = batch*count/batches, (batch+1)*count/batches
		}
		for i := start; i < end; i++ {
			sources[i+1] = clip(w.Sources[i].Summary, 16000/(end-start))
		}
		input["sources"] = sources
	}
	var result struct {
		Cards []struct {
			Front, Back string
			Source      int
		}
	}
	err := p.generate(ctx, `Create up to count distinct factual, self-contained flashcards. One specific question per front, a short accurate answer per back. Respect the learner's language and level. For vocabulary include natural translations. Avoid duplicates and trivia. When sources are supplied use only supported facts and give the numeric source key for each. If no sources use general knowledge and source 0. Return {"cards":[{"front":"...","back":"...","source":0}]}.`, input, &result)
	if err != nil {
		return err
	}
	before := len(w.Cards)
	for _, card := range result.Cards {
		front, back := strings.TrimSpace(card.Front), strings.TrimSpace(card.Back)
		if !validCard(front, back) || seen[normalize(front)] {
			continue
		}
		src := card.Source
		if len(sources) == 0 {
			src = 0
		}
		if len(sources) == 1 {
			for id := range sources {
				src = id
			}
		}
		if len(sources) > 0 && sources[src] == "" {
			continue
		}
		seen[normalize(front)] = true
		w.Cards = append(w.Cards, &pb.DraftCard{Front: front, Back: back, Source: int32(src)})
		if len(w.Cards)-before == n {
			break
		}
	}
	if len(w.Cards) == before {
		return errors.New("No new usable cards. Retry or give more specific material.")
	}
	return nil
}

func normalize(text string) string { return strings.ToLower(strings.Join(strings.Fields(text), " ")) }
func validCard(front, back string) bool {
	return front != "" && back != "" && utf8.RuneCountInString(front) <= 600 && utf8.RuneCountInString(back) <= 2000 && !strings.Contains(front+back, "\x00")
}
