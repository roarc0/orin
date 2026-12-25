package decks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
)

// ErrInvalidAppearance reports a color or icon outside the allowlists.
var ErrInvalidAppearance = errors.New("invalid deck color or icon")

// Colors are daisyUI theme tokens so a deck follows the active theme.
var colors = map[string]bool{
	"": true, "primary": true, "secondary": true, "accent": true,
	"info": true, "success": true, "warning": true, "error": true,
}

// Icons are Lucide names the frontend bundles.
var icons = map[string]bool{
	"": true, "layers": true, "book-open": true, "brain": true, "languages": true,
	"globe": true, "flask-conical": true, "calculator": true, "code": true,
	"palette": true, "landmark": true, "heart-pulse": true, "scale": true,
	"briefcase": true, "graduation-cap": true, "lightbulb": true, "sprout": true, "plane": true,
}

// ValidAppearance reports whether color and icon are allowed. Empty means the default.
func ValidAppearance(color, icon string) bool {
	return colors[color] && icons[icon]
}

// Appearance holds optional deck color and icon changes; nil keeps the current value.
type Appearance struct {
	Color *string
	Icon  *string
}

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

func (s *Service) CreateDeck(ctx context.Context, userID int64, name, description, color, icon string) (*dbsqlc.Deck, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "CreateDeck")
	defer span.End()

	if !ValidAppearance(color, icon) {
		return nil, ErrInvalidAppearance
	}
	d, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
		PublicID:    xid.New().String(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Color:       color,
		Icon:        icon,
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

func (s *Service) UpdateDeck(ctx context.Context, userID int64, publicID, name, description string, look Appearance) (*dbsqlc.Deck, error) {
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "UpdateDeck")
	defer span.End()

	if (look.Color != nil && !colors[*look.Color]) || (look.Icon != nil && !icons[*look.Icon]) {
		return nil, ErrInvalidAppearance
	}
	d, err := s.q.UpdateDeck(ctx, dbsqlc.UpdateDeckParams{
		PublicID: publicID, UserID: userID, Name: name, Description: description,
		Color: nullString(look.Color), Icon: nullString(look.Icon),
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

func nullString(v *string) sql.NullString {
	if v == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *v, Valid: true}
}
