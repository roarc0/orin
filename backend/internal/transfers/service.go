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
	db *sql.DB
	q  *dbsqlc.Queries
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db, q: dbsqlc.New(db)}
}

func (s *Service) BackupStatus(ctx context.Context) (time.Time, error) {
	var at sql.NullTime
	err := s.db.QueryRowContext(ctx, "SELECT max(verified_at) FROM backup_status").Scan(&at)
	return at.Time, err
}

type ExportResult struct {
	Job      *dbsqlc.TransferJob
	Data     []byte
	FileName string
}

type ImportResult struct {
	Skipped int32
	Job     *dbsqlc.TransferJob
	exporters.Totals
}

func (s *Service) CreateExport(ctx context.Context, userID int64, format, scope, scopeID string) (*ExportResult, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "CreateExport")
	defer span.End()

	if scope != "TRANSFER_SCOPE_DECK" && scope != "TRANSFER_SCOPE_USER" || (scope == "TRANSFER_SCOPE_DECK") != (scopeID != "") {
		return nil, fmt.Errorf("invalid export scope")
	}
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
	return s.ImportInto(ctx, userID, format, scope, data, "", false)
}

func (s *Service) ImportInto(ctx context.Context, userID int64, format, scope string, data []byte, destination string, skip bool) (*ImportResult, error) {
	if format != "TRANSFER_FORMAT_ANKI_APKG" && (destination != "" || skip) {
		return nil, fmt.Errorf("merge requires Anki")
	}
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "CreateImport")
	defer span.End()

	imported, err := decodeImport(format, data)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	q := s.q.WithTx(tx)
	job, err := q.CreateTransferJob(ctx, dbsqlc.CreateTransferJobParams{PublicID: xid.New().String(), UserID: userID, Direction: "import", Format: format, Scope: scope})
	if err != nil {
		return nil, err
	}
	var skipped int32
	if destination != "" || skip {
		if destination != "" {
			var id int64
			if err = tx.QueryRowContext(ctx, "SELECT id FROM decks WHERE NOT in_trash AND public_id=$1 AND user_id=$2 AND NOT archived FOR UPDATE", destination, userID).Scan(&id); err != nil {
				return nil, err
			}
		}
		preview, e := inspectAnki(ctx, tx, userID, imported, destination, skip)
		if e != nil {
			return nil, e
		}
		if skip {
			skipped = preview.Duplicates
		}
	}
	result, err := persistExternalImport(ctx, q, userID, imported, destination)
	if err != nil {
		return nil, err
	}
	if imported.Version != "" && imported.Totals != result.Totals {
		return nil, exporters.ErrInvalidBackup
	}
	updated, err := q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{PublicID: job.PublicID, Status: "done"})
	if err != nil {
		return nil, err
	}
	result.Skipped = skipped
	result.Job = &updated
	return result, tx.Commit()
}

func (s *Service) GetImport(ctx context.Context, userID int64, publicID string) (*dbsqlc.TransferJob, error) {
	return s.GetExport(ctx, userID, publicID)
}

func (s *Service) buildExport(ctx context.Context, userID int64, format, scope, scopeID string) ([]byte, string, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "buildExport")
	defer span.End()

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback()
	native := format == "TRANSFER_FORMAT_NATIVE_JSON"
	input, err := exportInput(ctx, s.q.WithTx(tx), userID, scope, scopeID, native)
	if err == nil {
		err = tx.Commit()
	}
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
		if scope == "TRANSFER_SCOPE_USER" {
			return data, "orin-library-" + time.Now().Format("2006-01-02") + ".json", err
		}
		return data, exportFileName(input, ".json"), err
	default:
		err := fmt.Errorf("unsupported export format %s", format)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, "", err
	}
}

func exportInput(ctx context.Context, q *dbsqlc.Queries, userID int64, scope, scopeID string, native bool) (exporters.ExportInput, error) {
	var decks []dbsqlc.ListDecksRow
	if scope == "TRANSFER_SCOPE_DECK" {
		deck, err := q.GetDeckByPublicID(ctx, dbsqlc.GetDeckByPublicIDParams{PublicID: scopeID, UserID: userID})
		if err != nil {
			return exporters.ExportInput{}, fmt.Errorf("get export deck: %w", err)
		}
		decks = []dbsqlc.ListDecksRow{dbsqlc.ListDecksRow(deck)}
	} else {
		rows, err := q.ListDecks(ctx, userID)
		if err != nil {
			return exporters.ExportInput{}, fmt.Errorf("list export decks: %w", err)
		}
		decks = rows
	}

	input := exporters.ExportInput{Decks: make([]exporters.DeckExport, 0, len(decks))}
	input.Scope = "user"
	if scope == "TRANSFER_SCOPE_DECK" {
		input.Scope = "deck"
	}
	cards := map[int64][]exporters.CardExport{}
	if native {
		logs, err := q.BackupReviews(ctx, dbsqlc.BackupReviewsParams{UserID: userID, Deck: scopeID})
		if err != nil {
			return input, err
		}
		reviews := map[int64][]exporters.ReviewExport{}
		for _, l := range logs {
			reviews[l.CardID] = append(reviews[l.CardID], exporters.ReviewExport{Rating: l.Rating, IntervalDays: l.IntervalDays, EaseFactor: l.EaseFactor, ReviewedAt: l.ReviewedAt.UTC()})
		}
		rows, err := q.BackupCards(ctx, dbsqlc.BackupCardsParams{UserID: userID, Deck: scopeID})
		if err != nil {
			return input, err
		}
		for _, c := range rows {
			card := exporters.CardExport{ID: c.PublicID, Template: c.Template, DueAt: c.DueAt.UTC(), IntervalDays: c.IntervalDays, EaseFactor: c.EaseFactor, Repetitions: int(c.Repetitions), Lapses: int(c.Lapses), Retired: c.Retired, Reviews: reviews[c.ID]}
			if c.LastReviewedAt.Valid {
				last := c.LastReviewedAt.Time.UTC()
				card.LastReviewedAt = &last
			}
			cards[c.NoteID] = append(cards[c.NoteID], card)
		}
	}
	for _, deck := range decks {
		deckOut := exporters.DeckExport{
			ID:          deck.PublicID,
			Name:        deck.Name,
			Description: deck.Description,
			Color:       deck.Color,
			Icon:        deck.Icon,
			Topics:      deck.Topics,
			Pinned:      deck.Pinned,
			Archived:    deck.Archived,
			NewLimit:    &deck.NewLimit,
			StudyZone:   deck.StudyZone,
		}
		noteRows, err := q.ListNotesByDeck(ctx, dbsqlc.ListNotesByDeckParams{PublicID: deck.PublicID, UserID: userID})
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
			noteOut.Flagged = noteRow.Flagged
			noteOut.Suspended = noteRow.Suspended
			noteOut.Cards = cards[noteRow.ID]
			deckOut.Notes = append(deckOut.Notes, noteOut)
		}
		input.Decks = append(input.Decks, deckOut)
	}
	return input, nil
}

func decodeImport(format string, data []byte) (*exporters.ImportResult, error) {
	switch format {
	case "TRANSFER_FORMAT_ANKI_APKG":
		return exporters.ImportAnkiAPKG(data)
	case "TRANSFER_FORMAT_NATIVE_JSON":
		return exporters.ImportNativeJSON(data)
	default:
		return nil, fmt.Errorf("unsupported import format %s", format)
	}
}

func persistExternalImport(ctx context.Context, q *dbsqlc.Queries, userID int64, imported *exporters.ImportResult, destination string) (*ImportResult, error) {
	result := &ImportResult{}
	existingNames, err := deckNameSet(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	for _, deck := range imported.Decks {
		if imported.Version == "" && len(deck.Notes) == 0 {
			continue
		}
		deckID := destination
		if deckID == "" {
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
			description := deck.Description
			if imported.Version == "" {
				description = importedDescription(description)
			}
			createdDeck, err := q.CreateDeck(ctx, dbsqlc.CreateDeckParams{
				PublicID:    xid.New().String(),
				UserID:      userID,
				Name:        deckName,
				Description: description,
				Color:       color,
				Icon:        icon,
				Topics:      deck.Topics,
				Pinned:      deck.Pinned,
				Archived:    deck.Archived,
				NewLimit:    decks.Limit(deck.NewLimit),
				StudyZone:   deck.StudyZone,
			})
			if err != nil {
				return nil, fmt.Errorf("create imported deck: %w", err)
			}
			result.Decks++
			deckID = createdDeck.PublicID
		}
		for _, importedNote := range deck.Notes {
			fieldsJSON, err := json.Marshal(importedNote.Fields)
			if err != nil {
				return nil, fmt.Errorf("marshal imported note: %w", err)
			}
			cardTypeID := "basic0000000000000000001"
			if importedNote.CardType == "cloze" {
				cardTypeID = "cloze0000000000000000001"
			}
			note, err := q.CreateNote(ctx, dbsqlc.CreateNoteParams{
				PublicID:   xid.New().String(),
				PublicID_2: deckID,
				UserID:     userID,
				PublicID_3: cardTypeID,
				Fields:     fieldsJSON,
			})
			if err != nil {
				return nil, fmt.Errorf("create imported note: %w", err)
			}
			if importedNote.Suspended {
				if err := q.SuspendRestoredNote(ctx, note.ID); err != nil {
					return nil, err
				}
			}
			if importedNote.Flagged {
				if _, err := q.SetNoteFlag(ctx, dbsqlc.SetNoteFlagParams{PublicID: note.PublicID, UserID: userID, Flagged: true}); err != nil {
					return nil, err
				}
			}
			result.Notes++
			cards := importedNote.Cards
			if len(cards) == 0 && imported.Version == "" {
				for _, tmpl := range notes.GenerateCardTemplates(importedNote.CardType, importedNote.Fields) {
					cards = append(cards, exporters.CardExport{Template: tmpl})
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
				var last sql.NullTime
				if importedCard.LastReviewedAt != nil {
					last = sql.NullTime{Time: *importedCard.LastReviewedAt, Valid: true}
				}
				card, err := q.CreateCard(ctx, dbsqlc.CreateCardParams{
					Retired: importedCard.Retired, LastReviewedAt: last,
					PublicID:     xid.New().String(),
					NoteID:       note.ID,
					Template:     template,
					DueAt:        dueAt,
					IntervalDays: intervalDays,
					EaseFactor:   easeFactor,
					Repetitions:  int32(importedCard.Repetitions),
					Lapses:       int32(importedCard.Lapses),
				})
				if err != nil {
					return nil, fmt.Errorf("create imported card: %w", err)
				}
				if importedCard.Retired {
					result.Retired++
				} else {
					result.Cards++
				}
				for _, log := range importedCard.Reviews {
					err = q.RestoreReview(ctx, dbsqlc.RestoreReviewParams{CardID: card.ID, Rating: log.Rating, ReviewedAt: log.ReviewedAt, IntervalDays: log.IntervalDays, EaseFactor: log.EaseFactor})
					if err != nil {
						return nil, err
					}
					result.Reviews++
				}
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

func deckNameSet(ctx context.Context, q *dbsqlc.Queries, userID int64) (map[string]struct{}, error) {
	decks, err := q.ListDecks(ctx, userID)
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
