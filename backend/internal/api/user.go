package api

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	userv1 "github.com/roarc/orin/api/go/user/v1"
	"github.com/roarc/orin/backend/internal/users"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserHandler struct {
	users *users.Service
}

func (h *UserHandler) GetCurrentUser(
	ctx context.Context,
	req *connect.Request[userv1.GetCurrentUserRequest],
) (*connect.Response[userv1.GetCurrentUserResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&userv1.GetCurrentUserResponse{
		Mode: p.Mode,
		User: &userv1.User{
			Theme:          u.Theme,
			PrimaryColor:   u.PrimaryColor,
			SecondaryColor: u.SecondaryColor,
			Id:             u.PublicID,
			Email:          u.Email,
			DisplayName:    u.DisplayName,
			Picture:        u.Picture,
			CreatedAt:      timestamppb.New(u.CreatedAt),
		},
	}), nil
}

func (h *UserHandler) SetTheme(ctx context.Context, req *connect.Request[userv1.SetThemeRequest]) (*connect.Response[userv1.SetThemeResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if err = h.users.SetTheme(ctx, p.Subject, req.Msg.Theme, req.Msg.PrimaryColor, req.Msg.SecondaryColor); err != nil {
		if errors.Is(err, users.ErrTheme) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not save your theme."))
	}
	return connect.NewResponse(&userv1.SetThemeResponse{}), nil
}

func (h *UserHandler) SyncProgress(ctx context.Context, req *connect.Request[userv1.SyncProgressRequest]) (*connect.Response[userv1.SyncProgressResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	u, err := h.users.ProvisionUser(ctx, p)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	row, err := h.users.SyncProgress(ctx, u.ID, req.Msg.Slot, req.Msg.Payload, req.Msg.Revision)
	switch {
	case errors.Is(err, users.ErrProgress):
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	case errors.Is(err, users.ErrConflict):
		return nil, connect.NewError(connect.CodeAborted, err)
	case err != nil:
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not sync progress."))
	}
	return connect.NewResponse(&userv1.SyncProgressResponse{Payload: row.Payload, Revision: row.Revision}), nil
}

func (h *UserHandler) AccountData(ctx context.Context, _ *connect.Request[userv1.AccountDataRequest]) (*connect.Response[userv1.AccountDataResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	data, err := h.users.AccountData(ctx, p.Subject)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, errors.New("Could not export this account."))
	}
	res := connect.NewResponse(&userv1.AccountDataResponse{Json: data})
	res.Header().Set("Cache-Control", "no-store")
	return res, nil
}

func (h *UserHandler) DeleteAccount(ctx context.Context, req *connect.Request[userv1.DeleteAccountRequest]) (*connect.Response[userv1.DeleteAccountResponse], error) {
	p, err := requirePrincipal(ctx)
	if err != nil {
		return nil, err
	}
	if p.Mode != "google" || req.Msg.ConfirmAccountId == "" {
		return nil, connect.NewError(connect.CodePermissionDenied, errors.New("Sign in and confirm your account."))
	}
	if err = h.users.DeleteAccount(ctx, p.Subject, req.Msg.ConfirmAccountId); err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("Could not delete the confirmed account."))
	}
	return connect.NewResponse(&userv1.DeleteAccountResponse{}), nil
}
