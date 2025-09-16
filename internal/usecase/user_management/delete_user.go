package user_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (uc *Usecase) DeleteUser(ctx context.Context, req *in.DeleteUserRequest) error {
	return uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Get user first
		user, err := uc.userQueryRepo.FindByID(ctx, req.UserID)
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
		}
		err = uc.userRepo.Delete(ctx, tx, user)
		if err != nil {
			return merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}
		return nil
	})
}
