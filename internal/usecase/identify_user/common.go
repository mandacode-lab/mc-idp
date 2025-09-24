package identifyuser

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userinfo"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) findOrCreateUser(ctx context.Context, serviceID userval.ServiceID, provider sharedval.Provider, oauthUserInfo *out.OAuthUserInfo) (*user.User, *userinfo.UserInfo, error) {
	// Validate provider
	if !provider.IsValid() {
		return nil, nil, merr.New(merr.ErrBadRequest, ErrInvalidProviderMsg, nil)
	}

	// Convert external provider ID to domain value object
	providerID, err := userval.ParseProviderID(oauthUserInfo.ProviderID)
	if err != nil {
		return nil, nil, merr.New(merr.ErrBadRequest, ErrInvalidProviderMsg, err)
	}

	// Try to find existing user
	existingUser, err := u.userQueryRepo.FindByIdentity(ctx, serviceID, provider, providerID)
	if err == nil {
		// User exists, get user info
		userInfo, err := u.userInfoQueryRepo.FindByUserID(ctx, existingUser.ID())
		if err != nil {
			return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}

		// Use domain service to detect and apply changes
		changes := u.userInfoService.DetectChanges(userInfo, oauthUserInfo.Nickname, oauthUserInfo.Email, oauthUserInfo.RawData)
		if u.userInfoService.ShouldUpdateUserInfo(changes) {
			err = u.userInfoService.ApplyChanges(userInfo, changes, oauthUserInfo.Nickname, oauthUserInfo.Email, oauthUserInfo.RawData)
			if err != nil {
				return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
			}

			err = u.txManager.WithTx(ctx, func(tx out.Tx) error {
				return u.userInfoRepo.Update(ctx, tx, userInfo)
			})
			if err != nil {
				return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
			}
		}

		return existingUser, userInfo, nil
	}

	// User doesn't exist, create new one using domain services
	var newUser *user.User
	var newUserInfo *userinfo.UserInfo

	err = u.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Create user directly using entity factory
		draftUser := user.DraftUser(serviceID, providerID, provider)
		createdUser, err := u.userRepo.Create(ctx, tx, draftUser)
		if err != nil {
			return err
		}
		newUser = createdUser

		// Create user info directly using entity factory
		draftUserInfo := userinfo.DraftUserInfo(oauthUserInfo.Nickname, oauthUserInfo.Email, oauthUserInfo.RawData)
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
