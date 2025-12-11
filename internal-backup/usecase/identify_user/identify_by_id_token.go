package identifyuser

import (
	"context"
	"encoding/json"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) IdentifyByIDToken(ctx context.Context, req *in.IdentifyByIDTokenRequest) (*in.UserIdentityResult, error) {
	// Verify client credentials with external service
	verifyResult, err := u.clientVerifier.VerifyClient(ctx, req.ClientAppID, req.ClientAppSecret)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrClientNotFoundMsg, err)
	}
	if verifyResult == nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, nil)
	}

	// Find OAuth client configuration
	oauthClient, err := u.oauthClientQueryRepo.FindByClientAppIDAndProvider(ctx, req.ClientAppID, req.Provider)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrOAuthClientNotFoundMsg, err)
	}

	// Get OAuth provider
	oauthProvider, exists := u.oauthProviders[req.Provider]
	if !exists {
		return nil, merr.New(merr.ErrBadRequest, ErrInvalidProviderMsg, nil)
	}

	// Verify ID token and extract user info using OAuth client's client ID
	oauthUserInfo, err := oauthProvider.VerifyIDToken(ctx, req.IDToken, oauthClient.OAuthClientID())
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, "invalid ID token", err)
	}

	// Find or create user
	user, userInfo, err := u.findOrCreateUser(ctx, verifyResult.ServiceID, req.Provider, oauthUserInfo)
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
