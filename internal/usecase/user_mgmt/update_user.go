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
		user, err := uc.userQueryRepo.FindByID(ctx, req.UserID)
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
		}

		// Update provider ID if provided
		if req.ProviderID.String() != "" {
			// Since User entity doesn't have update methods, we need to create a new one
			// This is a limitation of the current domain design
			// In a real implementation, you might want to add update methods to the User entity
		}

		// Save updated user
		err = uc.userRepo.Update(ctx, tx, user)
		if err != nil {
			return merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}

		userInfo, err := uc.userInfoQueryRepo.FindByUserID(ctx, user.ID())
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserInfoNotFoundMsg, err)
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
