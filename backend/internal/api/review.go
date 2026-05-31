package api

import (
	"context"

	"connectrpc.com/connect"
	reviewv1 "github.com/roarc/orin/api/go/review/v1"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ReviewHandler struct {
	reviews *reviews.Service
	users   *users.Service
}

func (h *ReviewHandler) GetDueCards(
	ctx context.Context,
	req *connect.Request[reviewv1.GetDueCardsRequest],
) (*connect.Response[reviewv1.GetDueCardsResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	limit := req.Msg.Limit
	if limit <= 0 {
		limit = 20
	}
	rows, err := h.reviews.GetDueCards(ctx, u.ID, req.Msg.DeckId, limit)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	cards := make([]*reviewv1.ReviewCard, len(rows))
	for i, r := range rows {
		fields, _ := jsonToStringMap(r.Fields)
		cards[i] = &reviewv1.ReviewCard{
			Id:       r.PublicID,
			NoteId:   r.NotePublicID,
			DeckId:   r.DeckPublicID,
			CardType: r.CardTypeName,
			Template: r.Template,
			Fields:   fields,
			DueAt:    timestamppb.New(r.DueAt),
		}
	}
	return connect.NewResponse(&reviewv1.GetDueCardsResponse{Cards: cards}), nil
}

func (h *ReviewHandler) SubmitReview(
	ctx context.Context,
	req *connect.Request[reviewv1.SubmitReviewRequest],
) (*connect.Response[reviewv1.SubmitReviewResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	nextDue, err := h.reviews.SubmitReview(ctx, u.ID, req.Msg.CardId, reviews.Rating(req.Msg.Rating))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&reviewv1.SubmitReviewResponse{
		NextDueAt: timestamppb.New(nextDue),
	}), nil
}
