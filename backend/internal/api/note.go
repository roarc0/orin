package api

import (
	"context"
	"encoding/json"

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
	rows, err := h.notes.ListNotes(ctx, u.ID, req.Msg.DeckId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	pbNotes := make([]*notev1.Note, len(rows))
	for i, r := range rows {
		fields, _ := jsonToStringMap(r.Fields)
		pbNotes[i] = &notev1.Note{
			Id:         r.PublicID,
			DeckId:     req.Msg.DeckId,
			CardTypeId: r.CardTypeName,
			Fields:     fields,
			CreatedAt:  timestamppb.New(r.CreatedAt),
			UpdatedAt:  timestamppb.New(r.UpdatedAt),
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
	return connect.NewResponse(&notev1.CreateNoteResponse{Note: noteToProto(n, req.Msg.Fields)}), nil
}

func (h *NoteHandler) GetNote(
	ctx context.Context,
	req *connect.Request[notev1.GetNoteRequest],
) (*connect.Response[notev1.GetNoteResponse], error) {
	return nil, connect.NewError(connect.CodeUnimplemented, nil)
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
	n, err := h.notes.UpdateNote(ctx, u.ID, req.Msg.Id, req.Msg.Fields)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&notev1.UpdateNoteResponse{Note: noteToProto(n, req.Msg.Fields)}), nil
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

func noteToProto(n *dbsqlc.Note, fields map[string]string) *notev1.Note {
	return &notev1.Note{
		Id:        n.PublicID,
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
