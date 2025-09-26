package usermgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (uc *Usecase) UpdateUser(ctx context.Context, req *in.UpdateUserRequest) (*in.UserResponse, error) {
	var result *in.UserResponse
	err := uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Get existing user
		user, err := uc.userQueryRepo.FindByPublicID(ctx, req.UserID)
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
		}

		// Get user info for potential updates
		userInfo, err := uc.userInfoQueryRepo.FindByUserID(ctx, user.ID())
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserInfoNotFoundMsg, err)
		}

		userInfoUpdated := false

		// Update nickname if provided
		if req.Nickname != nil && userInfo.Nickname() != *req.Nickname {
			userInfo.UpdateNickname(*req.Nickname)
			userInfoUpdated = true
		}

		// Update email if provided
		if req.Email != nil && userInfo.Email() != *req.Email {
			userInfo.UpdateEmail(*req.Email)
			userInfoUpdated = true
		}

		// Save updated user info if changed
		if userInfoUpdated {
			err = uc.userInfoRepo.Update(ctx, tx, userInfo)
			if err != nil {
				return merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
			}
		}

		result = &in.UserResponse{
			UserInfo: in.UserInfo{
				UserID:    user.PublicID(),
				Nickname:  userInfo.Nickname(),
				Email:     userInfo.Email(),
				Provider:  user.Provider(),
				CreatedAt: user.CreatedAt(),
				UpdatedAt: user.UpdatedAt(),
			},
		}
		return nil
	})
	return result, err
}
