package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"connectrpc.com/connect"
	notev1 "github.com/roarc/orin/api/go/note/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type NoteHandler struct {
	notes *notes.Service
	users *users.Service
}

func (h *NoteHandler) ListNotes(
	ctx context.Context,
	req *connect.Request[notev1.ListNotesRequest],
) (*connect.Response[notev1.ListNotesResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	rows, err := h.notes.ListNotes(ctx, u.ID, req.Msg.DeckId, req.Msg.FlaggedOnly)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	pbNotes := make([]*notev1.Note, len(rows))
	for i, r := range rows {
		fields, _ := jsonToStringMap(r.Fields)
		pbNotes[i] = &notev1.Note{
			Id:            r.PublicID,
			DeckId:        r.DeckPublicID,
			Revision:      r.Revision,
			ReviewCount:   r.ReviewCount,
			Lapses:        r.Lapses,
			HardestCardId: r.HardestCardID,
			Flagged:       r.Flagged,
			Suspended:     r.Suspended,
			CardTypeId:    notes.CardType(r.CardTypeName, fields),
			Fields:        fields,
			CreatedAt:     timestamppb.New(r.CreatedAt),
			UpdatedAt:     timestamppb.New(r.UpdatedAt),
		}
	}
	return connect.NewResponse(&notev1.ListNotesResponse{Notes: pbNotes}), nil
}

func (h *NoteHandler) CreateNote(
	ctx context.Context,
	req *connect.Request[notev1.CreateNoteRequest],
) (*connect.Response[notev1.CreateNoteResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	n, err := h.notes.CreateNote(ctx, u.ID, req.Msg.DeckId, req.Msg.CardTypeId, req.Msg.Fields)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&notev1.CreateNoteResponse{Note: noteToProto(n)}), nil
}

func (h *NoteHandler) GetNote(
	ctx context.Context,
	req *connect.Request[notev1.GetNoteRequest],
) (*connect.Response[notev1.GetNoteResponse], error) {
	uid, err := h.noteOwner(ctx)
	if err != nil {
		return nil, err
	}
	n, err := h.notes.GetNote(ctx, uid, req.Msg.Id)
	if err != nil {
		return browserResponse[notev1.GetNoteResponse](nil, err)
	}
	fields, err := jsonToStringMap(n.Fields)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&notev1.GetNoteResponse{Note: &notev1.Note{
		Id: n.PublicID, DeckId: n.DeckPublicID, Revision: n.Revision, Flagged: n.Flagged, Suspended: n.Suspended,
		CardTypeId: notes.CardType(n.CardTypeName, fields), Fields: fields, CreatedAt: timestamppb.New(n.CreatedAt), UpdatedAt: timestamppb.New(n.UpdatedAt),
	}}), nil
}

func (h *NoteHandler) UpdateNote(
	ctx context.Context,
	req *connect.Request[notev1.UpdateNoteRequest],
) (*connect.Response[notev1.UpdateNoteResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	n, err := h.notes.UpdateNote(ctx, u.ID, req.Msg.Id, req.Msg.Revision, req.Msg.Fields)
	if err != nil {
		return browserResponse[notev1.UpdateNoteResponse](nil, err)
	}
	return connect.NewResponse(&notev1.UpdateNoteResponse{Note: noteToProto(n)}), nil
}

func (h *NoteHandler) SetNoteFlag(
	ctx context.Context,
	req *connect.Request[notev1.SetNoteFlagRequest],
) (*connect.Response[notev1.SetNoteFlagResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := h.notes.SetNoteFlag(ctx, u.ID, req.Msg.Id, req.Msg.Flagged); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("note not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&notev1.SetNoteFlagResponse{}), nil
}

func (h *NoteHandler) DeleteNote(
	ctx context.Context,
	req *connect.Request[notev1.DeleteNoteRequest],
) (*connect.Response[notev1.DeleteNoteResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := h.notes.DeleteNote(ctx, u.ID, req.Msg.Id); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&notev1.DeleteNoteResponse{}), nil
}

func noteToProto(n *dbsqlc.Note) *notev1.Note {
	fields, _ := jsonToStringMap(n.Fields)
	return &notev1.Note{
		Id:        n.PublicID,
		Flagged:   n.Flagged,
		Fields:    fields,
		CreatedAt: timestamppb.New(n.CreatedAt),
		UpdatedAt: timestamppb.New(n.UpdatedAt),
	}
}

func jsonToStringMap(raw json.RawMessage) (map[string]string, error) {
	m := map[string]string{}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func (h *NoteHandler) noteOwner(ctx context.Context) (int64, error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return 0, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return 0, connect.NewError(connect.CodeInternal, err)
	}
	return u.ID, nil
}
func browserResponse[T any](msg *T, err error) (*connect.Response[T], error) {
	switch {
	case err == nil:
		return connect.NewResponse(msg), nil
	case errors.Is(err, sql.ErrNoRows):
		return nil, connect.NewError(connect.CodeNotFound, errors.New("Note unavailable."))
	case errors.Is(err, notes.ErrBatch), errors.Is(err, notes.ErrPaste), errors.Is(err, notes.ErrMask):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, notes.ErrConflict):
		return nil, connect.NewError(connect.CodeAborted, err)
	default:
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not complete the request. Refresh and try again."))
	}
}
func (h *NoteHandler) Browse(ctx context.Context, req *connect.Request[notev1.BrowseRequest]) (*connect.Response[notev1.BrowseResponse], error) {
	uid, err := h.noteOwner(ctx)
	if err != nil {
		return nil, err
	}
	return browserResponse(h.notes.Browse(ctx, uid, req.Msg))
}
func (h *NoteHandler) Batch(ctx context.Context, req *connect.Request[notev1.BatchRequest]) (*connect.Response[notev1.BatchResponse], error) {
	uid, err := h.noteOwner(ctx)
	if err != nil {
		return nil, err
	}
	return browserResponse(h.notes.Batch(ctx, uid, req.Msg.Changes))
}

func (h *NoteHandler) PasteNotes(ctx context.Context, req *connect.Request[notev1.PasteNotesRequest]) (*connect.Response[notev1.PasteNotesResponse], error) {
	uid, err := h.noteOwner(ctx)
	if err != nil {
		return nil, err
	}
	return browserResponse(h.notes.Paste(ctx, uid, req.Msg))
}

func (h *NoteHandler) MaskNotes(ctx context.Context, req *connect.Request[notev1.MaskNotesRequest]) (*connect.Response[notev1.MaskNotesResponse], error) {
	uid, err := h.noteOwner(ctx)
	if err != nil {
		return nil, err
	}
	return browserResponse(h.notes.Mask(ctx, uid, req.Msg))
}
