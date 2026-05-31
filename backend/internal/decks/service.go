package decks

import (
	"context"
	"fmt"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListDecks(ctx context.Context, userID int64) ([]dbsqlc.ListDecksRow, error) {
	rows, err := s.q.ListDecks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list decks: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateDeck(ctx context.Context, userID int64, name, description string) (*dbsqlc.Deck, error) {
	d, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
		PublicID:    xid.New().String(),
		UserID:      userID,
		Name:        name,
		Description: description,
	})
	if err != nil {
		return nil, fmt.Errorf("create deck: %w", err)
	}
	return &d, nil
}

func (s *Service) GetDeck(ctx context.Context, userID int64, publicID string) (*dbsqlc.Deck, error) {
	d, err := s.q.GetDeckByPublicID(ctx, dbsqlc.GetDeckByPublicIDParams{PublicID: publicID, UserID: userID})
	if err != nil {
		return nil, fmt.Errorf("get deck: %w", err)
	}
	return &d, nil
}

func (s *Service) UpdateDeck(ctx context.Context, userID int64, publicID, name, description string) (*dbsqlc.Deck, error) {
	d, err := s.q.UpdateDeck(ctx, dbsqlc.UpdateDeckParams{
		PublicID: publicID, UserID: userID, Name: name, Description: description,
	})
	if err != nil {
		return nil, fmt.Errorf("update deck: %w", err)
	}
	return &d, nil
}

func (s *Service) DeleteDeck(ctx context.Context, userID int64, publicID string) error {
	return s.q.DeleteDeck(ctx, dbsqlc.DeleteDeckParams{PublicID: publicID, UserID: userID})
}
