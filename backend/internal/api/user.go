package api

import (
	"context"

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
		User: &userv1.User{
			Id:          u.PublicID,
			Email:       u.Email,
			DisplayName: u.DisplayName,
			CreatedAt:   timestamppb.New(u.CreatedAt),
		},
	}), nil
}
