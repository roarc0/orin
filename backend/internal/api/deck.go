package api

import (
	"context"

	"connectrpc.com/connect"
	deckv1 "github.com/roarc/orin/api/go/deck/v1"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/decks"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type DeckHandler struct {
	decks *decks.Service
	users *users.Service
}

func (h *DeckHandler) provisionUser(ctx context.Context, p auth.Principal) (*dbsqlc.User, error) {
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return u, nil
}

func (h *DeckHandler) ListDecks(
	ctx context.Context,
	req *connect.Request[deckv1.ListDecksRequest],
) (*connect.Response[deckv1.ListDecksResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.provisionUser(ctx, p)
	if err != nil {
		return nil, err
	}
	rows, err := h.decks.ListDecks(ctx, u.ID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	pbDecks := make([]*deckv1.Deck, len(rows))
	for i, r := range rows {
		pbDecks[i] = rowToDeck(r)
	}
	return connect.NewResponse(&deckv1.ListDecksResponse{Decks: pbDecks}), nil
}

func (h *DeckHandler) CreateDeck(
	ctx context.Context,
	req *connect.Request[deckv1.CreateDeckRequest],
) (*connect.Response[deckv1.CreateDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.provisionUser(ctx, p)
	if err != nil {
		return nil, err
	}
	d, err := h.decks.CreateDeck(ctx, u.ID, req.Msg.Name, req.Msg.Description)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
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
	u, err := h.provisionUser(ctx, p)
	if err != nil {
		return nil, err
	}
	d, err := h.decks.GetDeck(ctx, u.ID, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(&deckv1.GetDeckResponse{Deck: deckToPb(d)}), nil
}

func (h *DeckHandler) UpdateDeck(
	ctx context.Context,
	req *connect.Request[deckv1.UpdateDeckRequest],
) (*connect.Response[deckv1.UpdateDeckResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.provisionUser(ctx, p)
	if err != nil {
		return nil, err
	}
	d, err := h.decks.UpdateDeck(ctx, u.ID, req.Msg.Id, req.Msg.Name, req.Msg.Description)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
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
	u, err := h.provisionUser(ctx, p)
	if err != nil {
		return nil, err
	}
	if err := h.decks.DeleteDeck(ctx, u.ID, req.Msg.Id); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&deckv1.DeleteDeckResponse{}), nil
}

func rowToDeck(r dbsqlc.ListDecksRow) *deckv1.Deck {
	return &deckv1.Deck{
		Id:          r.PublicID,
		Name:        r.Name,
		Description: r.Description,
		CardCount:   r.CardCount,
		DueCount:    r.DueCount,
		CreatedAt:   timestamppb.New(r.CreatedAt),
		UpdatedAt:   timestamppb.New(r.UpdatedAt),
	}
}

func deckToPb(d *dbsqlc.Deck) *deckv1.Deck {
	return &deckv1.Deck{
		Id:          d.PublicID,
		Name:        d.Name,
		Description: d.Description,
		CreatedAt:   timestamppb.New(d.CreatedAt),
		UpdatedAt:   timestamppb.New(d.UpdatedAt),
	}
}
