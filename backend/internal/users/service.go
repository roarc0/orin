package users

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rs/xid"
	"github.com/roarc/orin/backend/internal/auth"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ProvisionUser(ctx context.Context, p auth.Principal) (*dbsqlc.User, error) {
	existing, err := s.q.GetUserBySubject(ctx, p.Subject)
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("lookup user: %w", err)
	}
	u, err := s.q.CreateUser(ctx, dbsqlc.CreateUserParams{
		PublicID:        xid.New().String(),
		ExternalSubject: p.Subject,
		Email:           p.Email,
		DisplayName:     p.DisplayName,
	})
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (s *Service) GetByPublicID(ctx context.Context, publicID string) (*dbsqlc.User, error) {
	u, err := s.q.GetUserByPublicID(ctx, publicID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}
