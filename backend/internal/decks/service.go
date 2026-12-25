package decks

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	pb "github.com/roarc/orin/api/go/deck/v1"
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

var ErrSettings = errors.New("Check the daily limit, topics and time zone.")

func ValidSettings(topics string, limit *int32, zone string) bool {
	if len(topics) > 500 || strings.Count(topics, ",") >= 16 || strings.ContainsRune(topics, 0) || limit != nil && (*limit < -1 || *limit > 9999) || zone == "Local" {
		return false
	}
	_, err := time.LoadLocation(zone)
	return err == nil
}

func Limit(n *int32) sql.NullInt32 {
	if n == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: *n, Valid: true}
}

func optionalBool(b *bool) sql.NullBool {
	if b == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *b, Valid: true}
}

// Unset fields keep the current value.
type Appearance struct {
	Color            *string
	Icon             *string
	Pinned, Archived *bool
	Topics           *string
	NewLimit         *int32
	Zone             string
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

type NewDeck struct {
	Name, Description, Color, Icon, Topics string
	NewLimit                               *int32
	Zone, CopyFrom                         string
}

func (s *Service) CreateDeck(ctx context.Context, userID int64, name, description, color, icon string) (*dbsqlc.Deck, error) {
	return s.CreateWithSettings(ctx, userID, NewDeck{Name: name, Description: description, Color: color, Icon: icon})
}

func (s *Service) CreateWithSettings(ctx context.Context, userID int64, input NewDeck) (*dbsqlc.Deck, error) {
	if input.CopyFrom != "" {
		r, err := s.q.DuplicateDeck(ctx, dbsqlc.DuplicateDeckParams{SourceID: input.CopyFrom,
			Owner:     userID,
			CloneID:   xid.New().String(),
			CloneName: input.Name})
		return (*dbsqlc.Deck)(&r), err
	}
	if !ValidSettings(input.Topics, input.NewLimit, input.Zone) {
		return nil, ErrSettings
	}
	ctx, span := otel.Tracer("orin.decks").Start(ctx, "CreateDeck")
	defer span.End()

	if !ValidAppearance(input.Color, input.Icon) {
		return nil, ErrInvalidAppearance
	}
	d, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
		PublicID:    xid.New().String(),
		UserID:      userID,
		Name:        input.Name,
		Description: input.Description,
		Color:       input.Color,
		Icon:        input.Icon,
		Topics:      input.Topics,
		NewLimit:    Limit(input.NewLimit),
		StudyZone:   input.Zone,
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
	topics := nullString(look.Topics)
	if !ValidSettings(topics.String, look.NewLimit, look.Zone) {
		return nil, ErrSettings
	}
	d, err := s.q.UpdateDeck(ctx, dbsqlc.UpdateDeckParams{
		PublicID: publicID, UserID: userID, Name: name, Description: description,
		Color: nullString(look.Color), Icon: nullString(look.Icon),
		Topics:    topics,
		Pinned:    optionalBool(look.Pinned),
		Archived:  optionalBool(look.Archived),
		NewLimit:  Limit(look.NewLimit),
		StudyZone: look.Zone,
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

func (s *Service) Trash(ctx context.Context, uid int64, id string, removed bool) error {
	n, err := s.q.SetDeckTrash(ctx, dbsqlc.SetDeckTrashParams{UserID: uid, PublicID: id, InTrash: removed})
	if err == nil && n != 1 {
		return sql.ErrNoRows
	}
	return err
}

func (s *Service) ListTrash(ctx context.Context, uid int64) ([]dbsqlc.ListDeckTrashRow, error) {
	return s.q.ListDeckTrash(ctx, uid)
}

func (s *Service) SetTopics(ctx context.Context, uid int64, changes []*pb.TopicChange) error {
	if len(changes) < 1 || len(changes) > 2000 {
		return ErrSettings
	}
	input := map[string]map[string]string{}
	for _, c := range changes {
		if c == nil || c.Id == "" || input[c.Id] != nil || !ValidSettings(c.After, nil, "UTC") {
			return ErrSettings
		}
		input[c.Id] = map[string]string{"before": c.Before, "after": c.After}
	}
	raw, err := json.Marshal(input)
	if err != nil {
		return err
	}
	n, err := s.q.SetTopics(ctx, dbsqlc.SetTopicsParams{Owner: uid, Changes: raw, Expected: int32(len(input))})
	if err == nil && n != int64(len(input)) {
		return sql.ErrNoRows
	}
	return err
}
