package api

import (
	"context"
	"errors"
	"strconv"

	"connectrpc.com/connect"
	reviewv1 "github.com/roarc/orin/api/go/review/v1"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ReviewHandler struct {
	reviews *reviews.Service
	users   *users.Service
}

const maxReviewCardsLimit = 100

func (h *ReviewHandler) GetCards(
	ctx context.Context,
	req *connect.Request[reviewv1.GetCardsRequest],
) (*connect.Response[reviewv1.GetCardsResponse], error) {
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
	if limit > maxReviewCardsLimit {
		limit = maxReviewCardsLimit
	}
	offset, err := parsePageToken(req.Msg.PageToken)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	filter := normalizeReviewCardFilter(req.Msg.Filter)
	if req.Msg.DeckId == "" && filter != reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_DUE {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("choose a deck for this filter"))
	}
	rows, err := h.reviews.GetCards(ctx, u.ID, req.Msg.DeckId, int32(filter), limit+1, offset)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	hasNextPage := int32(len(rows)) > limit
	if hasNextPage {
		rows = rows[:limit]
	}
	cards := make([]*reviewv1.ReviewCard, len(rows))
	for i, r := range rows {
		cards[i] = reviewCardFromRow(r)
	}
	nextPageToken := ""
	if hasNextPage {
		nextPageToken = strconv.Itoa(int(offset + int32(len(rows))))
	}
	return connect.NewResponse(&reviewv1.GetCardsResponse{
		Cards:         cards,
		NextPageToken: nextPageToken,
	}), nil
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

func parsePageToken(token string) (int32, error) {
	if token == "" {
		return 0, nil
	}
	offset, err := strconv.Atoi(token)
	if err != nil || offset < 0 {
		return 0, errors.New("invalid page_token")
	}
	return int32(offset), nil
}

func normalizeReviewCardFilter(filter reviewv1.ReviewCardFilter) reviewv1.ReviewCardFilter {
	switch filter {
	case reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_ALL,
		reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_NOT_DUE,
		reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_DUE:
		return filter
	default:
		return reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_DUE
	}
}

func reviewCardFromRow(r dbsqlc.GetReviewCardsRow) *reviewv1.ReviewCard {
	fields, _ := jsonToStringMap(r.Fields)
	kind := notes.CardType(r.CardTypeName, fields)
	dueAt := timestamppb.New(r.DueAt)
	// Some legacy Anki imports overflowed the protobuf date range.
	if !dueAt.IsValid() {
		dueAt = nil
	}
	return &reviewv1.ReviewCard{
		Id:       r.PublicID,
		NoteId:   r.NotePublicID,
		DeckId:   r.DeckPublicID,
		CardType: kind,
		Template: notes.CardTemplate(kind, r.Template),
		Fields:   fields,
		DueAt:    dueAt,
		IsDue:    r.IsDue,
		Flagged:  r.Flagged,
	}
}
