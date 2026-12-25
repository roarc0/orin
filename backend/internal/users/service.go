package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"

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

var ErrTheme = errors.New("invalid theme or color")
var hexColor = regexp.MustCompile("^(#[0-9a-fA-F]{6})?$")

func (s *Service) SetTheme(ctx context.Context, subject, theme, primary, secondary string) error {
	if !hexColor.MatchString(primary) || !hexColor.MatchString(secondary) {
		return ErrTheme
	}
	switch theme {
	case "system", "light", "dark", "mint", "dim", "corporate", "nord", "midnight", "coffee", "rose", "amber":
	default:
		return ErrTheme
	}
	n, err := s.q.SaveTheme(ctx, dbsqlc.SaveThemeParams{ExternalSubject: subject, Theme: theme, PrimaryColor: primary, SecondaryColor: secondary})
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Service) AccountData(ctx context.Context, subject string) ([]byte, error) {
	return s.q.AccountData(ctx, subject)
}

func (s *Service) DeleteAccount(ctx context.Context, subject, id string) error {
	n, err := s.q.DeleteAccount(ctx, dbsqlc.DeleteAccountParams{ExternalSubject: subject, PublicID: id})
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	return err
}
