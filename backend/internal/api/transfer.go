package api

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	transferv1 "github.com/roarc/orin/api/go/transfer/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/transfers/exporters"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type TransferHandler struct {
	transfers *transfers.Service
	users     *users.Service
}

func (h *TransferHandler) BackupStatus(ctx context.Context, _ *connect.Request[transferv1.BackupStatusRequest]) (*connect.Response[transferv1.BackupStatusResponse], error) {
	if _, err := requirePrincipal(ctx); err != nil {
		return nil, err
	}
	at, err := h.transfers.BackupStatus(ctx)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("backup status unavailable"))
	}
	out := &transferv1.BackupStatusResponse{}
	if !at.IsZero() {
		out.VerifiedAt = timestamppb.New(at)
	}
	return connect.NewResponse(out), nil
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
	result, err := h.transfers.CreateExport(ctx, u.ID, format, scope, req.Msg.ScopeId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&transferv1.CreateExportResponse{
		Job:      jobToProto(result.Job),
		Data:     result.Data,
		FileName: result.FileName,
	}), nil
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

// Preview is read-only. Confirmation recomputes duplicates against current library contents.
func (h *TransferHandler) PreviewRestore(ctx context.Context, req *connect.Request[transferv1.PreviewRestoreRequest]) (*connect.Response[transferv1.PreviewRestoreResponse], error) {
	principal, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if req.Msg.Format == transferv1.TransferFormat_TRANSFER_FORMAT_ANKI_APKG {
		user, e := h.users.ProvisionUser(ctx, principal)
		if e != nil {
			return nil, connect.NewError(connect.CodeInternal, e)
		}
		out, e := h.transfers.PreviewAnki(ctx, user.ID, req.Msg.Data, req.Msg.Destination)
		if e != nil {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("Cannot preview this Anki package or destination."))
		}
		return connect.NewResponse(out), nil
	}
	in, err := exporters.ImportNativeJSON(req.Msg.Data)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	out := &transferv1.PreviewRestoreResponse{Version: in.Version, Notes: in.Totals.Notes, Cards: in.Totals.Cards, Reviews: in.Totals.Reviews, Retired: in.Totals.Retired}
	if !in.ExportedAt.IsZero() {
		out.ExportedAt = timestamppb.New(in.ExportedAt)
	}
	for _, d := range in.Decks {
		out.DeckNames = append(out.DeckNames, d.Name)
	}
	return connect.NewResponse(out), nil
}

func (h *TransferHandler) CreateImport(
	ctx context.Context,
	req *connect.Request[transferv1.CreateImportRequest],
) (*connect.Response[transferv1.CreateImportResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	result, err := h.transfers.ImportInto(ctx, u.ID, req.Msg.Format.String(), req.Msg.Scope.String(), req.Msg.Data, req.Msg.Destination, req.Msg.SkipDuplicates)
	if errors.Is(err, exporters.ErrBackupSize) || errors.Is(err, exporters.ErrInvalidBackup) || errors.Is(err, exporters.ErrBackupVersion) {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("Import failed. Check the file and try again."))
	}
	return connect.NewResponse(&transferv1.CreateImportResponse{
		Job: jobToProto(result.Job), Skipped: result.Skipped,
		Decks:   result.Decks,
		Notes:   result.Notes,
		Cards:   result.Cards,
		Reviews: result.Reviews,
		Retired: result.Retired,
	}), nil
}

func (h *TransferHandler) GetImport(
	ctx context.Context,
	req *connect.Request[transferv1.GetImportRequest],
) (*connect.Response[transferv1.GetImportResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	job, err := h.transfers.GetImport(ctx, u.ID, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&transferv1.GetImportResponse{Job: jobToProto(job)}), nil
}

func jobToProto(j *dbsqlc.TransferJob) *transferv1.TransferJob {
	return &transferv1.TransferJob{
		Id:          j.PublicID,
		Format:      transferFormatToProto(j.Format),
		Scope:       transferScopeToProto(j.Scope),
		Status:      transferStatusToProto(j.Status),
		ScopeId:     j.ScopeID.String,
		Error:       j.Error.String,
		ArtifactUrl: j.ArtifactUrl.String,
		CreatedAt:   timestamppb.New(j.CreatedAt),
		UpdatedAt:   timestamppb.New(j.UpdatedAt),
	}
}

func transferFormatToProto(format string) transferv1.TransferFormat {
	switch format {
	case "TRANSFER_FORMAT_NATIVE_JSON":
		return transferv1.TransferFormat_TRANSFER_FORMAT_NATIVE_JSON
	case "TRANSFER_FORMAT_ANKI_APKG":
		return transferv1.TransferFormat_TRANSFER_FORMAT_ANKI_APKG
	default:
		return transferv1.TransferFormat_TRANSFER_FORMAT_UNSPECIFIED
	}
}

func transferScopeToProto(scope string) transferv1.TransferScope {
	switch scope {
	case "TRANSFER_SCOPE_DECK":
		return transferv1.TransferScope_TRANSFER_SCOPE_DECK
	case "TRANSFER_SCOPE_USER":
		return transferv1.TransferScope_TRANSFER_SCOPE_USER
	default:
		return transferv1.TransferScope_TRANSFER_SCOPE_UNSPECIFIED
	}
}

func transferStatusToProto(status string) transferv1.TransferStatus {
	switch status {
	case "pending":
		return transferv1.TransferStatus_TRANSFER_STATUS_PENDING
	case "processing":
		return transferv1.TransferStatus_TRANSFER_STATUS_PROCESSING
	case "done":
		return transferv1.TransferStatus_TRANSFER_STATUS_DONE
	case "failed":
		return transferv1.TransferStatus_TRANSFER_STATUS_FAILED
	default:
		return transferv1.TransferStatus_TRANSFER_STATUS_UNSPECIFIED
	}
}
