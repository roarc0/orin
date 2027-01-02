package notes

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"slices"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type Service struct {
	db *sql.DB
	q  *dbsqlc.Queries
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db, q: dbsqlc.New(db)}
}

func (s *Service) ListNotes(ctx context.Context, userID int64, deckPublicID string, flaggedOnly bool) ([]dbsqlc.ListNotesByDeckRow, error) {
	ctx, span := otel.Tracer("orin.notes").Start(ctx, "ListNotes")
	defer span.End()

	rows, err := s.q.ListNotesByDeck(ctx, dbsqlc.ListNotesByDeckParams{
		PublicID:    deckPublicID,
		FlaggedOnly: flaggedOnly,
		UserID:      userID,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return rows, nil
}

func (s *Service) CreateNote(ctx context.Context, userID int64, deckPublicID, cardTypePublicID string, fields map[string]string) (*dbsqlc.Note, error) {
	ctx, span := otel.Tracer("orin.notes").Start(ctx, "CreateNote")
	defer span.End()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	n, err := CreateNoteTx(ctx, s.q.WithTx(tx), userID, deckPublicID, cardTypePublicID, fields)
	if err != nil {
		return nil, err
	}
	return n, tx.Commit()
}

// CreateNoteTx lets a batch share the same validation, card generation and transaction.
func CreateNoteTx(ctx context.Context, q *dbsqlc.Queries, userID int64, deckPublicID, cardTypePublicID string, fields map[string]string) (*dbsqlc.Note, error) {
	span := trace.SpanFromContext(ctx)
	ct, err := q.GetCardTypeByPublicID(ctx, cardTypePublicID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get card type: %w", err)
	}
	if err := validateFields(ct.Name, fields); err != nil {
		return nil, err
	}
	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("marshal fields: %w", err)
	}

	n, err := q.CreateNote(ctx, dbsqlc.CreateNoteParams{
		PublicID:   xid.New().String(),
		PublicID_2: deckPublicID,
		UserID:     userID,
		PublicID_3: cardTypePublicID,
		Fields:     fieldsJSON,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create note: %w", err)
	}

	if err := createCards(ctx, q, n.ID, GenerateCardTemplates(ct.Name, fields)); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return &n, nil
}

func createCards(ctx context.Context, q *dbsqlc.Queries, noteID int64, templates []string) error {
	for _, tmpl := range templates {
		if err := q.CreateDueCard(ctx, dbsqlc.CreateDueCardParams{
			PublicID: xid.New().String(), NoteID: noteID, Template: tmpl,
		}); err != nil {
			return fmt.Errorf("create card %q: %w", tmpl, err)
		}
	}
	return nil
}

func (s *Service) GetNote(ctx context.Context, uid int64, id string) (dbsqlc.GetNoteByPublicIDRow, error) {
	return s.q.GetNoteByPublicID(ctx, dbsqlc.GetNoteByPublicIDParams{PublicID: id, UserID: uid})
}

func (s *Service) UpdateNote(ctx context.Context, userID int64, publicID, revision string, fields map[string]string) (*dbsqlc.Note, error) {
	ctx, span := otel.Tracer("orin.notes").Start(ctx, "UpdateNote")
	defer span.End()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	existing, err := q.GetNoteByPublicID(ctx, dbsqlc.GetNoteByPublicIDParams{
		PublicID: publicID,
		UserID:   userID,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get note: %w", err)
	}

	fieldsJSON, err := json.Marshal(fields)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("marshal fields: %w", err)
	}
	if revision != "" && existing.Revision != revision {
		return nil, ErrConflict
	}
	var original map[string]string
	if err := json.Unmarshal(existing.Fields, &original); err != nil {
		return nil, fmt.Errorf("decode note fields: %w", err)
	}
	kind := CardType(existing.CardTypeName, original)
	if err := validateFields(kind, fields); err != nil {
		return nil, err
	}
	if err := q.ResumePausedNote(ctx, dbsqlc.ResumePausedNoteParams{UserID: userID, PublicID: publicID}); err != nil {
		return nil, fmt.Errorf("resume note: %w", err)
	}
	n, err := q.UpdateNote(ctx, dbsqlc.UpdateNoteParams{PublicID: publicID, Fields: fieldsJSON})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("update note: %w", err)
	}
	if kind == "cloze" || fields["orin_layout"] != "" || original["orin_layout"] != "" {
		templates := GenerateCardTemplates(kind, fields)
		cards, err := q.ListNoteCardStates(ctx, n.ID)
		if err != nil {
			return nil, err
		}
		for _, card := range cards {
			i := slices.Index(templates, CardTemplate(kind, card.Template))
			retired := i < 0
			if !retired {
				templates = slices.Delete(templates, i, i+1)
			}
			if retired != card.Retired {
				if err := q.SetCardRetired(ctx, dbsqlc.SetCardRetiredParams{ID: card.ID, Retired: retired}); err != nil {
					return nil, err
				}
			}
		}
		if err := createCards(ctx, q, n.ID, templates); err != nil {
			return nil, err
		}
	}
	return &n, tx.Commit()
}

func (s *Service) SetNoteFlag(ctx context.Context, userID int64, publicID string, flagged bool) error {
	if !flagged {
		if err := s.q.ResumePausedNote(ctx, dbsqlc.ResumePausedNoteParams{UserID: userID, PublicID: publicID}); err != nil {
			return err
		}
	}
	_, err := s.q.SetNoteFlag(ctx, dbsqlc.SetNoteFlagParams{
		PublicID: publicID, UserID: userID, Flagged: flagged,
	})
	return err
}

func (s *Service) DeleteNote(ctx context.Context, userID int64, publicID string) error {
	ctx, span := otel.Tracer("orin.notes").Start(ctx, "DeleteNote")
	defer span.End()

	err := s.q.DeleteNote(ctx, dbsqlc.DeleteNoteParams{PublicID: publicID, UserID: userID})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}
