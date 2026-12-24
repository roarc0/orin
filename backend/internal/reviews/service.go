package reviews

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) GetCards(ctx context.Context, userID int64, deckPublicID string, filter int32, limit int32, offset int32) ([]dbsqlc.GetReviewCardsRow, error) {
	ctx, span := otel.Tracer("orin.reviews").Start(ctx, "GetCards")
	defer span.End()

	rows, err := s.q.GetReviewCards(ctx, dbsqlc.GetReviewCardsParams{
		DeckPublicID: deckPublicID,
		UserID:       userID,
		Filter:       filter,
		LimitCount:   limit,
		OffsetCount:  offset,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get cards: %w", err)
	}
	return rows, nil
}

func (s *Service) SubmitReview(ctx context.Context, userID int64, cardPublicID string, rating Rating) (time.Time, error) {
	ctx, span := otel.Tracer("orin.reviews").Start(ctx, "SubmitReview")
	defer span.End()

	if rating < RatingAgain || rating > RatingEasy {
		return time.Time{}, fmt.Errorf("invalid rating")
	}
	card, err := s.q.GetCardByPublicID(ctx, cardPublicID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return time.Time{}, fmt.Errorf("get card: %w", err)
	}
	if card.UserID != userID {
		return time.Time{}, fmt.Errorf("not authorized")
	}

	state := CardState{
		EaseFactor:   card.EaseFactor,
		IntervalDays: card.IntervalDays,
		Repetitions:  int(card.Repetitions),
		Lapses:       int(card.Lapses),
	}
	now := time.Now()
	next := Schedule(state, rating, now)
	dueAt := NextDueAt(next, now)

	_, err = s.q.RecordReview(ctx, dbsqlc.RecordReviewParams{
		Rating:         int32(rating),
		PublicID:       cardPublicID,
		DueAt:          dueAt,
		IntervalDays:   next.IntervalDays,
		EaseFactor:     next.EaseFactor,
		Repetitions:    int32(next.Repetitions),
		Lapses:         int32(next.Lapses),
		LastReviewedAt: sql.NullTime{Time: now, Valid: true},
	})
	if err == sql.ErrNoRows {
		// Another tab or a retry already moved the card out of the due queue.
		current, err := s.q.GetCardByPublicID(ctx, cardPublicID)
		if err != nil {
			return time.Time{}, err
		}
		return current.DueAt, nil
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return time.Time{}, fmt.Errorf("record review: %w", err)
	}

	return dueAt, nil
}
