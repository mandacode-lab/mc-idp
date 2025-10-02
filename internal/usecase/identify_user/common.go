package identifyuser

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) findOrCreateUser(
	ctx context.Context,
	serviceID string,
	provider vo.Provider,
	oauthUserInfo *out.OAuthUserInfo,
) (*entity.User, *entity.UserInfo, error) {
	// Validate provider
	if !provider.IsValid() {
		return nil, nil, merr.New(merr.ErrBadRequest, ErrInvalidProviderMsg, nil)
	}

	// Get provider ID from OAuth user info
	providerID := oauthUserInfo.ProviderID

	// Try to find existing user
	existingUser, err := u.userQueryRepo.FindByIdentity(ctx, serviceID, provider, providerID)
	if err == nil {
		// User exists, get user info
		userInfo, err := u.userInfoQueryRepo.FindByUserID(ctx, existingUser.ID())
		if err != nil {
			return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}

		return existingUser, userInfo, nil
	}

	// User doesn't exist, create new one
	var newUser *entity.User
	var newUserInfo *entity.UserInfo

	err = u.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Create user
		draftUser := entity.DraftUser(serviceID, providerID, provider)
		createdUser, err := u.userRepo.Create(ctx, tx, draftUser)
		if err != nil {
			return err
		}
		newUser = createdUser

		// Create user info
		draftUserInfo := entity.DraftUserInfo(createdUser.ID(), oauthUserInfo.Nickname, oauthUserInfo.Email, oauthUserInfo.RawData)
		createdUserInfo, err := u.userInfoRepo.Create(ctx, tx, draftUserInfo)
		if err != nil {
			return err
		}
		newUserInfo = createdUserInfo

		return nil
	})
	if err != nil {
		return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}

	return newUser, newUserInfo, nil
}
