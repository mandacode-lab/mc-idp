package identify_user

import (
	"context"
	"encoding/json"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) IdentifyByToken(ctx context.Context, req *in.IdentifyByTokenRequest) (*in.UserIdentityResult, error) {
	// Verify client credentials with external service
	clientResult, err := u.clientAccessSvc.VerifyClient(ctx, req.ClientAppID, req.ClientAppSecret)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrClientNotFoundMsg, err)
	}

	if !clientResult.Verified {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidClientSecretMsg, nil)
	}

	// Get OAuth provider
	oauthProvider, exists := u.oauthProviders[req.Provider]
	if !exists {
		return nil, merr.New(merr.ErrBadRequest, ErrInvalidProviderMsg, nil)
	}

	// Get user info from OAuth provider using token
	oauthUserInfo, err := oauthProvider.GetUserInfo(ctx, req.Token)
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidTokenMsg, err)
	}

	// Find or create user
	user, userInfo, err := u.findOrCreateUser(ctx, clientResult.ServiceID, req.Provider, oauthUserInfo)
	if err != nil {
		return nil, err
	}

	// Extract raw data
	var rawData map[string]any
	if err := json.Unmarshal(oauthUserInfo.RawData, &rawData); err != nil {
		rawData = make(map[string]any)
	}

	return &in.UserIdentityResult{
		UserInfo: in.UserInfo{
			UserID:    user.PublicID(),
			Nickname:  userInfo.Nickname(),
			Email:     userInfo.Email(),
			Provider:  user.Provider(),
			CreatedAt: user.CreatedAt(),
			UpdatedAt: user.UpdatedAt(),
		},
		RawData: rawData,
	}, nil
}
