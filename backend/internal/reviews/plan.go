package reviews

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v3"
	pb "github.com/roarc/orin/api/go/review/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
)

func (s *Service) settings(ctx context.Context, uid int64) (*pb.StudySettings, error) {
	r, err := s.q.StudySettingsFor(ctx, uid)
	if err == sql.ErrNoRows {
		return &pb.StudySettings{Retention: 90}, nil
	}
	if err != nil {
		return nil, err
	}
	return &pb.StudySettings{Fsrs: r.Fsrs, Retention: r.Retention, DailyGoal: r.DailyGoal}, nil
}

// Rebuild per-card memory from immutable ratings. Undo and scheduler changes need no backfill.
func (s *Service) intervals(ctx context.Context, uid int64, ids []string, retention int32, now time.Time) (map[string]map[int32]float64, error) {
	data, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	logs, err := s.q.RecallHistory(ctx, db.RecallHistoryParams{Owner: uid, Ids: data})
	if err != nil {
		return nil, err
	}
	p := fsrs.DefaultParam()
	p.RequestRetention = float64(retention) / 100
	p.EnableShortTerm = false
	p.EnableFuzz = false
	scheduler := fsrs.NewFSRS(p)
	memory := make(map[string]fsrs.Card)
	for _, log := range logs {
		if log.Rating < 1 || log.Rating > 4 || log.ReviewedAt.After(now) {
			continue
		}
		memory[log.PublicID] = scheduler.Next(memory[log.PublicID], log.ReviewedAt, fsrs.Rating(log.Rating)).Card
	}
	result := make(map[string]map[int32]float64, len(ids))
	for _, id := range ids {
		days := make(map[int32]float64, 4)
		for rating, info := range scheduler.Repeat(memory[id], now) {
			days[int32(rating)] = float64(info.Card.ScheduledDays)
		}
		result[id] = days
	}
	return result, nil
}

func (s *Service) Preview(ctx context.Context, uid int64, rows []db.GetReviewCardsRow) (map[string]map[int32]float64, error) {
	settings, err := s.settings(ctx, uid)
	if err != nil || !settings.Fsrs {
		return nil, err
	}
	ids := []string{}
	for _, r := range rows {
		if r.IsDue {
			ids = append(ids, r.PublicID)
		}
	}
	return s.intervals(ctx, uid, ids, settings.Retention, time.Now())
}

func (s *Service) Plan(ctx context.Context, uid int64, settings *pb.StudySettings, save bool) (*pb.StudyPlanResponse, error) {
	out := &pb.StudyPlanResponse{}
	if save {
		return out, s.q.SaveStudySettings(ctx, db.SaveStudySettingsParams{UserID: uid, Fsrs: settings.Fsrs, Retention: settings.Retention, DailyGoal: settings.DailyGoal})
	}
	rows, err := s.GetCards(ctx, uid, "", 1, 100, 0)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.PublicID
	}
	now := time.Now()
	days, err := s.intervals(ctx, uid, ids, settings.Retention, now)
	if err != nil {
		return nil, err
	}
	out.Sample = int32(len(rows))
	for _, r := range rows {
		classic := Schedule(CardState{EaseFactor: r.EaseFactor, IntervalDays: r.IntervalDays, Repetitions: int(r.Repetitions)}, RatingGood, now).IntervalDays
		proposed := days[r.PublicID][int32(RatingGood)]
		if classic <= 7 {
			out.ClassicWeek++
		}
		if classic <= 30 {
			out.ClassicMonth++
		}
		if proposed <= 7 {
			out.FsrsWeek++
		}
		if proposed <= 30 {
			out.FsrsMonth++
		}
	}
	return out, nil
}
