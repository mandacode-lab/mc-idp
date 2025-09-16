package user_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (uc *Usecase) ListUsers(ctx context.Context, req *in.ListUserRequest) (*in.ListUserResponse, error) {
	filter := &out.UserListFilter{
		ServiceID:  req.ServiceID,
		Provider:   req.Provider,
		ProviderID: req.ProviderID,
	}

	order := out.UserListOrderCreatedAtDesc
	if req.Order == "created_at_asc" {
		order = out.UserListOrderCreatedAtAsc
	}

	options := &out.UserListOptions{
		Limit:  req.Limit,
		Offset: req.Offset,
		Order:  order,
	}

	users, total, err := uc.userQueryRepo.List(ctx, filter, options)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}

	userResponses := make([]*in.UserResponse, len(users))
	for i, user := range users {
		userInfo, err := uc.userInfoQueryRepo.FindByUserID(ctx, user.ID())
		if err != nil {
			return nil, merr.New(merr.ErrNotFound, ErrUserInfoNotFoundMsg, err)
		}

		userResponses[i] = &in.UserResponse{
			UserInfo: in.UserInfo{
				UserID:    user.PublicID(),
				Nickname:  userInfo.Nickname(),
				Email:     userInfo.Email(),
				Provider:  user.Provider(),
				CreatedAt: user.CreatedAt(),
				UpdatedAt: user.UpdatedAt(),
			},
		}
	}

	return &in.ListUserResponse{
		Users: userResponses,
		Total: total,
	}, nil
}
