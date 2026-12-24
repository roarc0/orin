package decks

import (
	"context"
	"fmt"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListDecks(ctx context.Context, userID int64) ([]dbsqlc.ListDecksRow, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "ListDecks")
	defer span.End()

	rows, err := s.q.ListDecks(ctx, userID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("list decks: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateDeck(ctx context.Context, userID int64, name, description string) (*dbsqlc.Deck, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "CreateDeck")
	defer span.End()

	d, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
		PublicID:    xid.New().String(),
		UserID:      userID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create deck: %w", err)
	}
	return &d, nil
}

func (s *Service) GetDeck(ctx context.Context, userID int64, publicID string) (*dbsqlc.GetDeckByPublicIDRow, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "GetDeck")
	defer span.End()

	d, err := s.q.GetDeckByPublicID(ctx, dbsqlc.GetDeckByPublicIDParams{PublicID: publicID, UserID: userID})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get deck: %w", err)
	}
	return &d, nil
}

func (s *Service) UpdateDeck(ctx context.Context, userID int64, publicID, name, description string) (*dbsqlc.Deck, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "UpdateDeck")
	defer span.End()

	d, err := s.q.UpdateDeck(ctx, dbsqlc.UpdateDeckParams{
		PublicID: publicID, UserID: userID, Name: name, Description: description,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("update deck: %w", err)
	}
	return &d, nil
}

func (s *Service) DeleteDeck(ctx context.Context, userID int64, publicID string) error {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "DeleteDeck")
	defer span.End()

	err := s.q.DeleteDeck(ctx, dbsqlc.DeleteDeckParams{PublicID: publicID, UserID: userID})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}
