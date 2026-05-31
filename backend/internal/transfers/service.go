package transfers

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/rs/xid"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
)

type Service struct {
	q *dbsqlc.Queries
}

func NewService(q *dbsqlc.Queries) *Service {
	return &Service{q: q}
}

func (s *Service) CreateExport(ctx context.Context, userID int64, format, scope, scopeID string) (*dbsqlc.TransferJob, []byte, error) {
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
		return nil, nil, fmt.Errorf("create transfer job: %w", err)
	}

	data, buildErr := s.buildExport(ctx, userID, scope, scopeID)
	if buildErr != nil {
		s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{ //nolint:errcheck
			PublicID: job.PublicID,
			Status:   "failed",
			Error:    sql.NullString{String: buildErr.Error(), Valid: true},
		})
		return nil, nil, buildErr
	}

	updated, err := s.q.UpdateTransferJobStatus(ctx, dbsqlc.UpdateTransferJobStatusParams{
		PublicID: job.PublicID,
		Status:   "done",
	})
	if err != nil {
		return nil, nil, err
	}
	return &updated, data, nil
}

func (s *Service) GetExport(ctx context.Context, userID int64, publicID string) (*dbsqlc.TransferJob, error) {
	job, err := s.q.GetTransferJobByPublicID(ctx, dbsqlc.GetTransferJobByPublicIDParams{
		PublicID: publicID,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get transfer job: %w", err)
	}
	return &job, nil
}

func (s *Service) buildExport(ctx context.Context, userID int64, scope, scopeID string) ([]byte, error) {
	_ = scope
	_ = scopeID
	input := exporters.ExportInput{}
	return exporters.ExportNativeJSON(input)
}
