package transfers

import (
	"context"
	"database/sql"
	"fmt"

	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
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

func (s *Service) CreateExport(ctx context.Context, userID int64, format, scope, scopeID string) (*dbsqlc.TransferJob, []byte, error) {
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
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, nil, err
	}
	return &updated, data, nil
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

func (s *Service) buildExport(ctx context.Context, userID int64, scope, scopeID string) ([]byte, error) {
	ctx, span := otel.Tracer("orin.transfers").Start(ctx, "buildExport")
	defer span.End()

	_ = scope
	_ = scopeID
	input := exporters.ExportInput{}
	data, err := exporters.ExportNativeJSON(input)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	return data, err
}
