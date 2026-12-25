package reviews

import (
	"context"
	"time"
	_ "time/tzdata"

	pb "github.com/roarc/orin/api/go/review/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
)

func (s *Service) Stats(ctx context.Context, uid int64, now time.Time, zone *time.Location) (*pb.StatsResponse, error) {
	y, m, d := now.In(zone).Date()
	// The SQL date parameter must not shift when the database runs in UTC.
	today := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	history, err := s.q.StudyDays(ctx, db.StudyDaysParams{Owner: uid, Zone: zone.String(), Today: today})
	if err != nil {
		return nil, err
	}
	schedule, err := s.q.StudySchedule(ctx, db.StudyScheduleParams{Owner: uid, Zone: zone.String(), Today: today, CurrentTimeAt: now})
	if err != nil {
		return nil, err
	}
	settings, err := s.settings(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := &pb.StatsResponse{Settings: settings, Today: today.Format(time.DateOnly)}
	for _, r := range history {
		if r.DaysAgo >= 0 {
			out.Days = append(out.Days, &pb.StudyDay{DeckId: r.PublicID, DaysAgo: r.DaysAgo, Reviews: r.Reviews, Missed: r.Missed, Introduced: r.Introduced})
		}
	}
	var deck *pb.DeckStats
	for _, r := range schedule {
		if deck == nil || deck.Id != r.PublicID {
			deck = &pb.DeckStats{Id: r.PublicID, Name: r.Name, Forecast: make([]int32, 7)}
			out.Decks = append(out.Decks, deck)
		}
		deck.Due += r.Due
		deck.Difficult += r.Difficult
		deck.Recommended += r.Recommended
		deck.MissingHistory = deck.MissingHistory || r.MissingHistory
		if r.DayIndex < 7 {
			deck.Forecast[r.DayIndex] = r.Scheduled
		}
	}
	return out, nil
}
