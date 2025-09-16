package identify_user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userinfo"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) findOrCreateUser(ctx context.Context, serviceIDStr string, provider shared.Provider, oauthUserInfo *out.OAuthUserInfo) (*user.User, *userinfo.UserInfo, error) {
	// Parse service ID
	serviceID, err := userval.ParseServiceID(serviceIDStr)
	if err != nil {
		return nil, nil, merr.New(merr.ErrBadRequest, ErrInvalidClientIDMsg, err)
	}

	// Try to find existing user
	filter := &out.UserListFilter{
		ServiceID:  &serviceID,
		Provider:   &provider,
		ProviderID: &oauthUserInfo.ProviderID,
	}
	options := &out.UserListOptions{
		Limit:  1,
		Offset: 0,
		Order:  out.UserListOrderCreatedAtDesc,
	}

	users, _, err := u.userQueryRepo.List(ctx, filter, options)
	if err == nil && len(users) > 0 {
		existingUser := users[0]
		// User exists, get user info
		userInfo, err := u.userInfoQueryRepo.FindByUserID(ctx, existingUser.ID())
		if err != nil {
			return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
		}

		// Update user info if needed
		if userInfo.Nickname() != oauthUserInfo.Nickname || userInfo.Email() != oauthUserInfo.Email {
			userInfo.UpdateNickname(oauthUserInfo.Nickname)
			userInfo.UpdateEmail(oauthUserInfo.Email)
			userInfo.UpdateRawData(oauthUserInfo.RawData)

			err = u.txManager.WithTx(ctx, func(tx out.Tx) error {
				return u.userInfoRepo.Update(ctx, tx, userInfo)
			})
			if err != nil {
				return nil, nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
			}
		}

		return existingUser, userInfo, nil
	}

	// User doesn't exist, create new one
	var newUser *user.User
	var newUserInfo *userinfo.UserInfo

	err = u.txManager.WithTx(ctx, func(tx out.Tx) error {
		// Create user
		draftUser := user.DraftUser(serviceID, oauthUserInfo.ProviderID, provider)
		createdUser, err := u.userRepo.Create(ctx, tx, draftUser)
		if err != nil {
			return err
		}
		newUser = createdUser

		// Create user info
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
