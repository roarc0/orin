package api

import (
	"context"
	"fmt"

	"connectrpc.com/connect"
	transferv1 "github.com/roarc/orin/api/go/transfer/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TransferHandler struct {
	transfers *transfers.Service
	users     *users.Service
}

func (h *TransferHandler) CreateExport(
	ctx context.Context,
	req *connect.Request[transferv1.CreateExportRequest],
) (*connect.Response[transferv1.CreateExportResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	format := req.Msg.Format.String()
	scope := req.Msg.Scope.String()
	job, artifactData, err := h.transfers.CreateExport(ctx, u.ID, format, scope, req.Msg.ScopeId)
	_ = artifactData // artifact returned directly to caller in future; job tracks status
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&transferv1.CreateExportResponse{Job: jobToProto(job)}), nil
}

func (h *TransferHandler) GetExport(
	ctx context.Context,
	req *connect.Request[transferv1.GetExportRequest],
) (*connect.Response[transferv1.GetExportResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	job, err := h.transfers.GetExport(ctx, u.ID, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&transferv1.GetExportResponse{Job: jobToProto(job)}), nil
}

func (h *TransferHandler) CreateImport(
	ctx context.Context,
	req *connect.Request[transferv1.CreateImportRequest],
) (*connect.Response[transferv1.CreateImportResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, fmt.Errorf("import not implemented"))
}

func (h *TransferHandler) GetImport(
	ctx context.Context,
	req *connect.Request[transferv1.GetImportRequest],
) (*connect.Response[transferv1.GetImportResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, fmt.Errorf("import not implemented"))
}

func jobToProto(j *dbsqlc.TransferJob) *transferv1.TransferJob {
	return &transferv1.TransferJob{
		Id:          j.PublicID,
		ScopeId:     j.ScopeID.String,
		Error:       j.Error.String,
		ArtifactUrl: j.ArtifactUrl.String,
		CreatedAt:   timestamppb.New(j.CreatedAt),
		UpdatedAt:   timestamppb.New(j.UpdatedAt),
	}
}
