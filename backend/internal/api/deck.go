package api

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"connectrpc.com/connect"
	deckv1 "github.com/roarc/orin/api/go/deck/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DeckHandler struct {
	decks *decks.Service
	users *users.Service
}

func (h *DeckHandler) ListDecks(
	ctx context.Context,
	req *connect.Request[deckv1.ListDecksRequest],
) (*connect.Response[deckv1.ListDecksResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	rows, err := h.decks.ListDecks(ctx, u.ID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	pbDecks := make([]*deckv1.Deck, len(rows))
	for i, r := range rows {
		pbDecks[i] = rowToDeck(r)
	}
	out := &deckv1.ListDecksResponse{Decks: pbDecks}
	if req.Msg.IncludeTrash {
		items, e := h.decks.ListTrash(ctx, u.ID)
		if e != nil {
			return nil, deckError(e)
		}
		for _, item := range items {
			out.Trash = append(out.Trash, &deckv1.Deck{Id: item.PublicID, Name: item.Name})
		}
	}
	return connect.NewResponse(out), nil
}

func (h *DeckHandler) CreateDeck(
	ctx context.Context,
	req *connect.Request[deckv1.CreateDeckRequest],
) (*connect.Response[deckv1.CreateDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	name := strings.TrimSpace(req.Msg.Name)
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("deck name is required"))
	}
	d, err := h.decks.CreateWithSettings(ctx, u.ID, decks.NewDeck{
		Name: name, Description: req.Msg.Description, Color: req.Msg.Color, Icon: req.Msg.Icon,
		Topics:   req.Msg.Topics,
		NewLimit: req.Msg.NewLimit,
		Zone:     req.Msg.Zone,
		CopyFrom: req.Msg.CopyFrom,
	})
	if err != nil {
		return nil, deckError(err)
	}
	return connect.NewResponse(&deckv1.CreateDeckResponse{Deck: deckToPb(d)}), nil
}

func (h *DeckHandler) GetDeck(
	ctx context.Context,
	req *connect.Request[deckv1.GetDeckRequest],
) (*connect.Response[deckv1.GetDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	d, err := h.decks.GetDeck(ctx, u.ID, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&deckv1.GetDeckResponse{Deck: rowToDeck(dbsqlc.ListDecksRow(*d))}), nil
}

func (h *DeckHandler) UpdateDeck(
	ctx context.Context,
	req *connect.Request[deckv1.UpdateDeckRequest],
) (*connect.Response[deckv1.UpdateDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	name := strings.TrimSpace(req.Msg.Name)
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("deck name is required"))
	}
	look := decks.Appearance{
		Color:    req.Msg.Color,
		Icon:     req.Msg.Icon,
		Topics:   req.Msg.Topics,
		NewLimit: req.Msg.NewLimit,
		Zone:     req.Msg.Zone,
		Pinned:   req.Msg.Pinned,
		Archived: req.Msg.Archived,
	}
	d, err := h.decks.UpdateDeck(ctx, u.ID, req.Msg.Id, name, req.Msg.Description, look)
	if err != nil {
		return nil, deckError(err)
	}
	return connect.NewResponse(&deckv1.UpdateDeckResponse{Deck: deckToPb(d)}), nil
}

func (h *DeckHandler) DeleteDeck(
	ctx context.Context,
	req *connect.Request[deckv1.DeleteDeckRequest],
) (*connect.Response[deckv1.DeleteDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := h.decks.Trash(ctx, u.ID, req.Msg.Id, true); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&deckv1.DeleteDeckResponse{}), nil
}

func deckError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return connect.NewError(connect.CodeNotFound, errors.New("deck unavailable"))
	}
	if errors.Is(err, decks.ErrInvalidAppearance) || errors.Is(err, decks.ErrSettings) {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	return connect.NewError(connect.CodeInternal, err)
}

func rowToDeck(r dbsqlc.ListDecksRow) *deckv1.Deck {
	return &deckv1.Deck{
		Id:             r.PublicID,
		Name:           r.Name,
		Description:    r.Description,
		CardCount:      r.CardCount,
		Pinned:         r.Pinned,
		Archived:       r.Archived,
		Topics:         r.Topics,
		NewLimit:       r.NewLimit,
		NewCount:       r.NewCount,
		LearningCount:  r.LearningCount,
		MatureCount:    r.MatureCount,
		HeldCount:      r.HeldCount,
		LastStudied:    r.LastStudied,
		DueCount:       r.DueCount,
		SuspendedCount: r.SuspendedCount,
		Color:          r.Color,
		Icon:           r.Icon,
		CreatedAt:      timestamppb.New(r.CreatedAt),
		UpdatedAt:      timestamppb.New(r.UpdatedAt),
	}
}

func deckToPb(d *dbsqlc.Deck) *deckv1.Deck {
	return &deckv1.Deck{
		Id:          d.PublicID,
		Name:        d.Name,
		Pinned:      d.Pinned,
		Archived:    d.Archived,
		Topics:      d.Topics,
		NewLimit:    d.NewLimit,
		Description: d.Description,
		Color:       d.Color,
		Icon:        d.Icon,
		CreatedAt:   timestamppb.New(d.CreatedAt),
		UpdatedAt:   timestamppb.New(d.UpdatedAt),
	}
}

func (h *DeckHandler) RestoreDeck(ctx context.Context, req *connect.Request[deckv1.RestoreDeckRequest]) (*connect.Response[deckv1.RestoreDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err = h.decks.Trash(ctx, u.ID, req.Msg.Id, false); err != nil {
		return nil, deckError(err)
	}
	return connect.NewResponse(&deckv1.RestoreDeckResponse{}), nil
}
func (h *DeckHandler) SetTopics(ctx context.Context, req *connect.Request[deckv1.SetTopicsRequest]) (*connect.Response[deckv1.SetTopicsResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err = h.decks.SetTopics(ctx, u.ID, req.Msg.Changes); err != nil {
		return nil, deckError(err)
	}
	return connect.NewResponse(&deckv1.SetTopicsResponse{}), nil
}
