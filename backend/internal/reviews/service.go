package reviews

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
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
	return s.Queue(ctx, userID, deckPublicID, filter, limit, offset, "", "")
}

func (s *Service) Queue(ctx context.Context, userID int64, deckPublicID string, filter, limit, offset int32, focus, topic string) ([]dbsqlc.GetReviewCardsRow, error) {
	ctx, span := otel.Tracer("orin.reviews").Start(ctx, "GetCards")
	defer span.End()

	rows, err := s.q.GetReviewCards(ctx, dbsqlc.GetReviewCardsParams{
		DeckPublicID: deckPublicID,
		Focus:        focus,
		Topic:        topic,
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

func (s *Service) ByIDs(ctx context.Context, userID int64, ids []string) ([]dbsqlc.GetReviewCardsRow, error) {
	return s.q.GetReviewCards(ctx, dbsqlc.GetReviewCardsParams{UserID: userID, Filter: 2, Selected: strings.Join(ids, ","), LimitCount: int32(len(ids))})
}

// Smart returns cards for a timed session. Due cards are mixed by difficulty;
// otherwise it samples learned cards that are not due yet, favoring missed ones.
func (s *Service) Smart(ctx context.Context, userID int64, deckIDs []string, due bool, limit int32) ([]dbsqlc.GetReviewCardsRow, error) {
	scope := strings.Join(deckIDs, ",")
	var ids []string
	var err error
	if due {
		ids, err = s.q.SmartQueue(ctx, dbsqlc.SmartQueueParams{UserID: userID, Decks: scope, LimitCount: limit})
	} else {
		ids, err = s.q.SmartRefreshers(ctx, dbsqlc.SmartRefreshersParams{UserID: userID, Decks: scope, LimitCount: limit})
	}
	if err != nil {
		return nil, fmt.Errorf("smart queue: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.ByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(rows, func(a, b dbsqlc.GetReviewCardsRow) int {
		return slices.Index(ids, a.PublicID) - slices.Index(ids, b.PublicID)
	})
	return rows, nil
}

type Result struct {
	NextDueAt time.Time
	ReviewID  int64
	// Paused reports that repeated misses set the note aside for editing.
	Paused bool
}

func (s *Service) SubmitReview(ctx context.Context, userID int64, cardPublicID string, rating Rating) (Result, error) {
	return s.Grade(ctx, userID, cardPublicID, rating, time.Time{})
}

func (s *Service) Grade(ctx context.Context, userID int64, cardPublicID string, rating Rating, expected time.Time) (Result, error) {
	ctx, span := otel.Tracer("orin.reviews").Start(ctx, "SubmitReview")
	defer span.End()

	if rating < RatingAgain || rating > RatingEasy {
		return Result{}, fmt.Errorf("invalid rating")
	}
	card, err := s.q.GetCardByPublicID(ctx, cardPublicID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return Result{}, fmt.Errorf("get card: %w", err)
	}
	if card.UserID != userID {
		return Result{}, fmt.Errorf("not authorized")
	}

	if !expected.IsZero() && !expected.Equal(card.DueAt) {
		return Result{NextDueAt: card.DueAt}, nil
	}
	settings, err := s.settings(ctx, userID)
	if err != nil {
		return Result{}, err
	}
	state := CardState{
		EaseFactor:   card.EaseFactor,
		IntervalDays: card.IntervalDays,
		Repetitions:  int(card.Repetitions),
		Lapses:       int(card.Lapses),
	}
	now := time.Now()
	next := Schedule(state, rating, now)
	if settings.Fsrs {
		days, err := s.intervals(ctx, userID, []string{cardPublicID}, settings.Retention, now)
		if err != nil {
			return Result{}, err
		}
		next.IntervalDays = days[cardPublicID][int32(rating)]
	}
	dueAt := NextDueAt(next, now)

	recorded, err := s.q.RecordReview(ctx, dbsqlc.RecordReviewParams{
		UserID:        userID,
		Rating:        int32(rating),
		PublicID:      cardPublicID,
		DueAt:         dueAt,
		ExpectedDueAt: card.DueAt,
		IntervalDays:  next.IntervalDays,
		EaseFactor:    next.EaseFactor,
		Repetitions:   int32(next.Repetitions),
		Lapses:        int32(next.Lapses),
		ReviewedAt:    sql.NullTime{Time: now, Valid: true},
	})
	if err == sql.ErrNoRows {
		// Another tab or a retry already moved the card out of the due queue.
		current, err := s.q.GetCardByPublicID(ctx, cardPublicID)
		if err != nil {
			return Result{}, err
		}
		return Result{NextDueAt: current.DueAt}, nil
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return Result{}, fmt.Errorf("record review: %w", err)
	}

	return Result{NextDueAt: dueAt, ReviewID: recorded.ReviewID, Paused: recorded.Paused}, nil
}

func (s *Service) UndoReview(ctx context.Context, userID, reviewID int64) error {
	_, err := s.q.UndoReview(ctx, dbsqlc.UndoReviewParams{UserID: userID, ReviewID: reviewID})
	return err
}
