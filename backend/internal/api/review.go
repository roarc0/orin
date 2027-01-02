package api

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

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

// IDs travel to SQL as one comma-separated value.
func validIDs(ids []string) bool {
	return len(ids) <= maxReviewCardsLimit && !slices.ContainsFunc(ids, func(id string) bool {
		return id == "" || len(id) > 100 || strings.Contains(id, ",")
	})
}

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
	if ids := req.Msg.Ids; len(ids) > 0 {
		if !validIDs(ids) {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid card ids"))
		}
		rows, err := h.reviews.ByIDs(ctx, u.ID, ids)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}
		out := &reviewv1.GetCardsResponse{}
		for _, row := range rows {
			out.Cards = append(out.Cards, reviewCardFromRow(row))
		}
		return connect.NewResponse(out), nil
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
	focus := req.Msg.Focus
	smart := focus == "smart"
	if smart {
		if filter == reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_ALL || req.Msg.DeckId != "" || req.Msg.Topic != "" || offset != 0 || !validIDs(req.Msg.DeckIds) {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid session"))
		}
	} else if len(req.Msg.DeckIds) > 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("deck_ids requires the smart focus"))
	} else if focus != "" && ((focus != "weak" && focus != "recent" && focus != "coach") || filter != reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_ALL) || len(req.Msg.Topic) > 500 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid session"))
	}
	if !smart && req.Msg.DeckId == "" && focus == "" && filter != reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_DUE {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("choose a deck for this filter"))
	}
	var rows []dbsqlc.GetReviewCardsRow
	if smart {
		// Grading reshuffles the mix, so callers refetch from the start instead of paging.
		rows, err = h.reviews.Smart(ctx, u.ID, req.Msg.DeckIds, filter == reviewv1.ReviewCardFilter_REVIEW_CARD_FILTER_DUE, limit)
	} else {
		rows, err = h.reviews.Queue(ctx, u.ID, req.Msg.DeckId, int32(filter), limit+1, offset, focus, req.Msg.Topic)
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	hasNextPage := int32(len(rows)) > limit
	if hasNextPage {
		rows = rows[:limit]
	}
	intervals, err := h.reviews.Preview(ctx, u.ID, rows)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	cards := make([]*reviewv1.ReviewCard, len(rows))
	for i, r := range rows {
		cards[i] = reviewCardFromRow(r)
		if days := intervals[r.PublicID]; days != nil {
			cards[i].IntervalDays = days
		}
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
	var due time.Time
	if t := req.Msg.ExpectedDueAt; t != nil {
		if !t.IsValid() || t.AsTime().IsZero() {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid due date"))
		}
		due = t.AsTime()
	}
	result, err := h.reviews.Grade(ctx, u.ID, req.Msg.CardId, reviews.Rating(req.Msg.Rating), due)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("card unavailable"))
	}
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&reviewv1.SubmitReviewResponse{
		NextDueAt: timestamppb.New(result.NextDueAt),
		ReviewId:  result.ReviewID,
		Paused:    result.Paused,
	}), nil
}

func (h *ReviewHandler) UndoReview(
	ctx context.Context,
	req *connect.Request[reviewv1.UndoReviewRequest],
) (*connect.Response[reviewv1.UndoReviewResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if err := h.reviews.UndoReview(ctx, u.ID, req.Msg.ReviewId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("this rating can no longer be undone"))
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&reviewv1.UndoReviewResponse{}), nil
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
	var intervals map[int32]float64
	if r.IsDue {
		state := reviews.CardState{EaseFactor: r.EaseFactor, IntervalDays: r.IntervalDays, Repetitions: int(r.Repetitions), Lapses: int(r.Lapses)}
		intervals = make(map[int32]float64, 4)
		now := time.Now()
		for rating := reviews.RatingAgain; rating <= reviews.RatingEasy; rating++ {
			intervals[int32(rating)] = reviews.Schedule(state, rating, now).IntervalDays
		}
	}
	return &reviewv1.ReviewCard{
		IntervalDays: intervals,
		Id:           r.PublicID,
		NoteId:       r.NotePublicID,
		DeckId:       r.DeckPublicID,
		CardType:     kind,
		Template:     notes.CardTemplate(kind, r.Template),
		Fields:       fields,
		DueAt:        dueAt,
		IsDue:        r.IsDue,
		Flagged:      r.Flagged,
	}
}

func (h *ReviewHandler) Stats(ctx context.Context, req *connect.Request[reviewv1.StatsRequest]) (*connect.Response[reviewv1.StatsResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	zone, err := time.LoadLocation(req.Msg.Timezone)
	if err != nil || zone == time.Local {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("Unknown time zone."))
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	result, err := h.reviews.Stats(ctx, u.ID, time.Now(), zone)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not load study history."))
	}
	return connect.NewResponse(result), nil
}

func (h *ReviewHandler) StudyPlan(ctx context.Context, req *connect.Request[reviewv1.StudyPlanRequest]) (*connect.Response[reviewv1.StudyPlanResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	settings := req.Msg.Settings
	if settings == nil || settings.Retention < 75 || settings.Retention > 97 || settings.DailyGoal < 0 || settings.DailyGoal > 1000 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid study settings"))
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out, err := h.reviews.Plan(ctx, u.ID, settings, req.Msg.Save)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(out), nil
}
