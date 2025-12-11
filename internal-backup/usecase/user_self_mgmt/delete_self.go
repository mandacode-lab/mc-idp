package userselfmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (uc *Usecase) DeleteSelf(ctx context.Context, req *in.DeleteSelfRequest) error {
	// Verify client credentials with external service (SSAM)
	verifyResult, err := uc.clientVerifier.VerifyClient(ctx, req.ClientAppID, req.ClientAppSecret)
	if err != nil {
		return merr.New(merr.ErrUnauthorized, ErrClientNotFoundMsg, err)
	}

	if verifyResult == nil {
		return merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, nil)
	}

	return uc.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Find user by public ID
		user, err := uc.userQueryRepo.FindByPublicID(ctx, req.UserID)
		if err != nil {
			return merr.New(merr.ErrNotFound, ErrUserNotFoundMsg, err)
		}

		// Verify user belongs to this service
		if user.ServiceID() != verifyResult.ServiceID {
			return merr.New(merr.ErrForbidden, ErrUnauthorizedAccessMsg, nil)
		}

		// Delete user
		err = uc.userRepo.Delete(ctx, tx, user)
		if err != nil {
			return merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}

		return nil
	})
}
