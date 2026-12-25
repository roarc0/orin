package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/roarc/orin/backend/internal/auth"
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

func (s *Service) ProvisionUser(ctx context.Context, p auth.Principal) (*dbsqlc.User, error) {
	ctx, span := otel.Tracer("orin.users").Start(ctx, "ProvisionUser")
	defer span.End()

	existing, err := s.q.GetUserBySubject(ctx, p.Subject)
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("lookup user: %w", err)
	}
	u, err := s.q.CreateUser(ctx, dbsqlc.CreateUserParams{
		PublicID:        xid.New().String(),
		ExternalSubject: p.Subject,
		Email:           p.Email,
		DisplayName:     p.DisplayName,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (s *Service) GetByPublicID(ctx context.Context, publicID string) (*dbsqlc.User, error) {
	ctx, span := otel.Tracer("orin.users").Start(ctx, "GetByPublicID")
	defer span.End()

	u, err := s.q.GetUserByPublicID(ctx, publicID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

var ErrTheme = errors.New("unknown theme")

func (s *Service) SetTheme(ctx context.Context, subject, theme string) error {
	switch theme {
	case "system", "light", "dark", "mint", "dim", "corporate", "nord", "midnight", "coffee", "rose", "amber":
	default:
		return ErrTheme
	}
	n, err := s.q.SaveTheme(ctx, dbsqlc.SaveThemeParams{ExternalSubject: subject, Theme: theme})
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}
