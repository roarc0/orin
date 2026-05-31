package api

import (
	"context"
	"fmt"
	"net/http"

	"connectrpc.com/connect"
	deckv1connect "github.com/roarc/orin/api/go/deck/v1/deckv1connect"
	notev1connect "github.com/roarc/orin/api/go/note/v1/notev1connect"
	reviewv1connect "github.com/roarc/orin/api/go/review/v1/reviewv1connect"
	transferv1connect "github.com/roarc/orin/api/go/transfer/v1/transferv1connect"
	userv1connect "github.com/roarc/orin/api/go/user/v1/userv1connect"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/decks"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/roarc/orin/backend/internal/reviews"
	"github.com/roarc/orin/backend/internal/transfers"
	"github.com/roarc/orin/backend/internal/users"
)

func NewMux(
	userSvc *users.Service,
	deckSvc *decks.Service,
	noteSvc *notes.Service,
	reviewSvc *reviews.Service,
	transferSvc *transfers.Service,
) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(userv1connect.NewUserServiceHandler(&UserHandler{users: userSvc}))
	mux.Handle(deckv1connect.NewDeckServiceHandler(&DeckHandler{decks: deckSvc, users: userSvc}))
	mux.Handle(notev1connect.NewNoteServiceHandler(&NoteHandler{notes: noteSvc, users: userSvc}))
	mux.Handle(reviewv1connect.NewReviewServiceHandler(&ReviewHandler{reviews: reviewSvc, users: userSvc}))
	mux.Handle(transferv1connect.NewTransferServiceHandler(&TransferHandler{transfers: transferSvc, users: userSvc}))
	return mux
}

func requirePrincipal(ctx context.Context) (auth.Principal, error) {
	p, ok := auth.PrincipalFromContext(ctx)
	if !ok {
		return auth.Principal{}, connect.NewError(connect.CodeUnauthenticated, fmt.Errorf("no principal"))
	}
	return p, nil
}
