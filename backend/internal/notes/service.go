package notes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) ListNotes(ctx context.Context, userID int64, deckPublicID string) ([]dbsqlc.ListNotesByDeckRow, error) {
	rows, err := s.q.ListNotesByDeck(ctx, dbsqlc.ListNotesByDeckParams{
		PublicID: deckPublicID,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateNote(ctx context.Context, userID int64, deckPublicID, cardTypePublicID string, fields map[string]string) (*dbsqlc.Note, error) {
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal fields: %w", err)
	}

	n, err := s.q.CreateNote(ctx, dbsqlc.CreateNoteParams{
		PublicID:   xid.New().String(),
		PublicID_2: deckPublicID,
		UserID:     userID,
		PublicID_3: cardTypePublicID,
		Fields:     fieldsJSON,
	})
	if err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}

	ct, err := s.q.GetCardTypeByPublicID(ctx, cardTypePublicID)
	if err != nil {
		return nil, fmt.Errorf("get card type: %w", err)
	}
	templates := GenerateCardTemplates(ct.Name, fields)
	for _, tmpl := range templates {
		if _, err := s.q.CreateCard(ctx, dbsqlc.CreateCardParams{
			PublicID: xid.New().String(),
			NoteID:   n.ID,
			Template: tmpl,
			DueAt:    time.Now(),
		}); err != nil {
			return nil, fmt.Errorf("create card %q: %w", tmpl, err)
		}
	}
	return &n, nil
}

func (s *Service) UpdateNote(ctx context.Context, userID int64, publicID string, fields map[string]string) (*dbsqlc.Note, error) {
	// Verify ownership first
	_, err := s.q.GetNoteByPublicID(ctx, dbsqlc.GetNoteByPublicIDParams{
		PublicID: publicID,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get note: %w", err)
	}

	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("marshal fields: %w", err)
	}
	n, err := s.q.UpdateNote(ctx, dbsqlc.UpdateNoteParams{PublicID: publicID, Fields: fieldsJSON})
	if err != nil {
		return nil, fmt.Errorf("update note: %w", err)
	}
	return &n, nil
}

func (s *Service) DeleteNote(ctx context.Context, userID int64, publicID string) error {
	return s.q.DeleteNote(ctx, dbsqlc.DeleteNoteParams{PublicID: publicID, UserID: userID})
}
