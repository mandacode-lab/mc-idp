package user_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

func (uc *Usecase) GetUser(ctx context.Context, req *in.GetUserRequest) (*in.UserResponse, error) {
	user, err := uc.userQueryRepo.FindByID(ctx, req.UserID)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
	}

	userInfo, err := uc.userInfoQueryRepo.FindByUserID(ctx, user.ID())
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrUserInfoNotFoundMsg, err)
	}

	return &in.UserResponse{
		UserInfo: in.UserInfo{
			UserID:    user.PublicID(),
			Nickname:  userInfo.Nickname(),
			Email:     userInfo.Email(),
			Provider:  user.Provider(),
			CreatedAt: user.CreatedAt(),
			UpdatedAt: user.UpdatedAt(),
		},
	}, nil
}

func (uc *Usecase) GetUserByPublicID(ctx context.Context, req *in.GetUserByPublicIDRequest) (*in.UserResponse, error) {
	user, err := uc.userQueryRepo.FindByPublicID(ctx, req.PublicID)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
	}

	userInfo, err := uc.userInfoQueryRepo.FindByUserID(ctx, user.ID())
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrUserInfoNotFoundMsg, err)
	}

	return &in.UserResponse{
		UserInfo: in.UserInfo{
			UserID:    user.PublicID(),
			Nickname:  userInfo.Nickname(),
			Email:     userInfo.Email(),
			Provider:  user.Provider(),
			CreatedAt: user.CreatedAt(),
			UpdatedAt: user.UpdatedAt(),
		},
	}, nil
}
