package transfers

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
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

type ExportResult struct {
	Job      *dbsqlc.TransferJob
	Data     []byte
	FileName string
}

type ImportResult struct {
	Job   *dbsqlc.TransferJob
	Decks int32
	Notes int32
	Cards int32
}

func (s *Service) CreateExport(ctx context.Context, userID int64, format, scope, scopeID string) (*ExportResult, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "CreateExport")
	defer span.End()

	scopeIDNull := sql.NullString{String: scopeID, Valid: scopeID != ""}
	job, err := s.q.CreateTransferJob(ctx, dbsqlc.CreateTransferJobParams{
		PublicID:  xid.New().String(),
		UserID:    userID,
		Direction: "export",
		Format:    format,
		Scope:     scope,
		ScopeID:   scopeIDNull,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create transfer job: %w", err)
	}

	data, fileName, buildErr := s.buildExport(ctx, userID, format, scope, scopeID)
	if buildErr != nil {
		s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{ //nolint:errcheck
			PublicID: job.PublicID,
			Status:   "failed",
			Error:    sql.NullString{String: buildErr.Error(), Valid: true},
		})
		return nil, buildErr
	}

	updated, err := s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{
		PublicID:    job.PublicID,
		Status:      "done",
		ArtifactUrl: sql.NullString{String: fileName, Valid: true},
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	return &ExportResult{Job: &updated, Data: data, FileName: fileName}, nil
}

func (s *Service) GetExport(ctx context.Context, userID int64, publicID string) (*dbsqlc.TransferJob, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "GetExport")
	defer span.End()

	job, err := s.q.GetTransferJobByPublicID(ctx, dbsqlc.GetTransferJobByPublicIDParams{
		PublicID: publicID,
		UserID:   userID,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("get transfer job: %w", err)
	}
	return &job, nil
}

func (s *Service) CreateImport(ctx context.Context, userID int64, format, scope string, data []byte) (*ImportResult, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "CreateImport")
	defer span.End()

	job, err := s.q.CreateTransferJob(ctx, dbsqlc.CreateTransferJobParams{
		PublicID:  xid.New().String(),
		UserID:    userID,
		Direction: "import",
		Format:    format,
		Scope:     scope,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create transfer job: %w", err)
	}

	result, importErr := s.importData(ctx, userID, format, data)
	if importErr != nil {
		s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{ //nolint:errcheck
			PublicID: job.PublicID,
			Status:   "failed",
			Error:    sql.NullString{String: importErr.Error(), Valid: true},
		})
		return nil, importErr
	}

	updated, err := s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{
		PublicID: job.PublicID,
		Status:   "done",
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, err
	}
	result.Job = &updated
	return result, nil
}

func (s *Service) GetImport(ctx context.Context, userID int64, publicID string) (*dbsqlc.TransferJob, error) {
	return s.GetExport(ctx, userID, publicID)
}

func (s *Service) buildExport(ctx context.Context, userID int64, format, scope, scopeID string) ([]byte, string, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "buildExport")
	defer span.End()

	input, err := s.exportInput(ctx, userID, scope, scopeID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, "", err
	}

	switch format {
	case "TRANSFER_FORMAT_ANKI_APKG":
		data, err := exporters.ExportAnkiAPKG(input)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return data, exportFileName(input, ".apkg"), err
	case "TRANSFER_FORMAT_NATIVE_JSON":
		data, err := exporters.ExportNativeJSON(input)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		return data, exportFileName(input, ".json"), err
	default:
		err := fmt.Errorf("unsupported export format %s", format)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, "", err
	}
}

func (s *Service) exportInput(ctx context.Context, userID int64, scope, scopeID string) (exporters.ExportInput, error) {
	var decks []dbsqlc.ListDecksRow
	if scope == "TRANSFER_SCOPE_DECK" {
		deck, err := s.q.GetDeckByPublicID(ctx, dbsqlc.GetDeckByPublicIDParams{PublicID: scopeID, UserID: userID})
		if err != nil {
			return exporters.ExportInput{}, fmt.Errorf("get export deck: %w", err)
		}
		decks = []dbsqlc.ListDecksRow{dbsqlc.ListDecksRow(deck)}
	} else {
		rows, err := s.q.ListDecks(ctx, userID)
		if err != nil {
			return exporters.ExportInput{}, fmt.Errorf("list export decks: %w", err)
		}
		decks = rows
	}

	input := exporters.ExportInput{Decks: make([]exporters.DeckExport, 0, len(decks))}
	for _, deck := range decks {
		deckOut := exporters.DeckExport{ID: deck.PublicID, Name: deck.Name, Description: deck.Description, Color: deck.Color, Icon: deck.Icon}
		noteRows, err := s.q.ListNotesByDeck(ctx, dbsqlc.ListNotesByDeckParams{PublicID: deck.PublicID, UserID: userID})
		if err != nil {
			return exporters.ExportInput{}, fmt.Errorf("list export notes: %w", err)
		}
		for _, noteRow := range noteRows {
			fields := map[string]string{}
			if err := json.Unmarshal(noteRow.Fields, &fields); err != nil {
				return exporters.ExportInput{}, fmt.Errorf("decode note fields: %w", err)
			}
			noteOut := exporters.NoteExport{
				ID:       noteRow.PublicID,
				CardType: noteRow.CardTypeName,
				Fields:   fields,
			}
			cardRows, err := s.q.GetCardsByNoteID(ctx, noteRow.ID)
			if err != nil {
				return exporters.ExportInput{}, fmt.Errorf("list export cards: %w", err)
			}
			for _, card := range cardRows {
				noteOut.Cards = append(noteOut.Cards, exporters.CardExport{
					ID:           card.PublicID,
					Template:     card.Template,
					DueAt:        card.DueAt,
					IntervalDays: card.IntervalDays,
					EaseFactor:   card.EaseFactor,
					Repetitions:  int(card.Repetitions),
					Lapses:       int(card.Lapses),
				})
			}
			deckOut.Notes = append(deckOut.Notes, noteOut)
		}
		input.Decks = append(input.Decks, deckOut)
	}
	return input, nil
}

func (s *Service) importData(ctx context.Context, userID int64, format string, data []byte) (*ImportResult, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("import data is empty")
	}
	switch format {
	case "TRANSFER_FORMAT_ANKI_APKG":
		imported, err := exporters.ImportAnkiAPKG(data)
		if err != nil {
			return nil, err
		}
		return s.persistExternalImport(ctx, userID, imported)
	case "TRANSFER_FORMAT_NATIVE_JSON":
		imported, err := exporters.ImportNativeJSON(data)
		if err != nil {
			return nil, err
		}
		return s.persistExternalImport(ctx, userID, imported)
	default:
		return nil, fmt.Errorf("unsupported import format %s", format)
	}
}

func (s *Service) persistExternalImport(ctx context.Context, userID int64, imported *exporters.ImportResult) (*ImportResult, error) {
	result := &ImportResult{}
	existingNames, err := s.deckNameSet(ctx, userID)
	if err != nil {
		return nil, err
	}
	for _, deck := range imported.Decks {
		deckName := strings.TrimSpace(deck.Name)
		if deckName == "" {
			deckName = "Imported deck"
		}
		deckName = uniqueDeckName(deckName, existingNames)
		existingNames[strings.ToLower(deckName)] = struct{}{}
		color, icon := deck.Color, deck.Icon
		if !decks.ValidAppearance(color, icon) {
			color, icon = "", ""
		}
		createdDeck, err := s.q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
			PublicID:    xid.New().String(),
			UserID:      userID,
			Name:        deckName,
			Description: importedDescription(deck.Description),
			Color:       color,
			Icon:        icon,
		})
		if err != nil {
			return nil, fmt.Errorf("create imported deck: %w", err)
		}
		result.Decks++
		for _, importedNote := range deck.Notes {
			fieldsJSON, err := json.Marshal(importedNote.Fields)
			if err != nil {
				return nil, fmt.Errorf("marshal imported note: %w", err)
			}
			cardTypeID := "basic0000000000000000001"
			if importedNote.CardType == "cloze" {
				cardTypeID = "cloze0000000000000000001"
			}
			note, err := s.q.CreateNote(ctx, dbsqlc.CreateNoteParams{
				PublicID:   xid.New().String(),
				PublicID_2: createdDeck.PublicID,
				UserID:     userID,
				PublicID_3: cardTypeID,
				Fields:     fieldsJSON,
			})
			if err != nil {
				return nil, fmt.Errorf("create imported note: %w", err)
			}
			result.Notes++
			cards := importedNote.Cards
			if len(cards) == 0 {
				for _, tmpl := range notes.GenerateCardTemplates(importedNote.CardType, importedNote.Fields) {
					cards = append(cards, exporters.ImportedCard{Template: tmpl})
				}
			}
			for _, importedCard := range cards {
				dueAt := importedCard.DueAt
				if dueAt.IsZero() {
					dueAt = time.Now()
				}
				intervalDays := importedCard.IntervalDays
				if intervalDays <= 0 {
					intervalDays = 1
				}
				easeFactor := importedCard.EaseFactor
				if easeFactor <= 0 {
					easeFactor = 2.5
				}
				template := importedCard.Template
				if template == "" {
					template = "front"
				}
				if _, err := s.q.CreateCard(ctx, dbsqlc.CreateCardParams{
					PublicID:     xid.New().String(),
					NoteID:       note.ID,
					Template:     template,
					DueAt:        dueAt,
					IntervalDays: intervalDays,
					EaseFactor:   easeFactor,
					Repetitions:  int32(importedCard.Repetitions),
					Lapses:       int32(importedCard.Lapses),
				}); err != nil {
					return nil, fmt.Errorf("create imported card: %w", err)
				}
				result.Cards++
			}
		}
	}
	return result, nil
}

func importedDescription(description string) string {
	description = strings.TrimSpace(description)
	if description == "" {
		return "Imported from external source"
	}
	return description
}

func (s *Service) deckNameSet(ctx context.Context, userID int64) (map[string]struct{}, error) {
	decks, err := s.q.ListDecks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list decks for import naming: %w", err)
	}
	out := map[string]struct{}{}
	for _, deck := range decks {
		out[strings.ToLower(strings.TrimSpace(deck.Name))] = struct{}{}
	}
	return out, nil
}

func uniqueDeckName(base string, existing map[string]struct{}) string {
	if _, ok := existing[strings.ToLower(base)]; !ok {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s (%d)", base, i)
		if _, ok := existing[strings.ToLower(candidate)]; !ok {
			return candidate
		}
	}
}

func exportFileName(input exporters.ExportInput, ext string) string {
	base := "orin-export"
	if len(input.Decks) == 1 && input.Decks[0].Name != "" {
		base = input.Decks[0].Name
	}
	base = strings.ToLower(strings.TrimSpace(base))
	base = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r == '-' || r == '_' || r == ' ' {
			return '-'
		}
		return -1
	}, base)
	base = strings.Trim(base, "-")
	if base == "" {
		base = "orin-export"
	}
	return base + ext
}
