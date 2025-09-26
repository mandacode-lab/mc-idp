package identifyuser

import (
	"context"
	"encoding/json"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/mandacode-idp/pkg/utils"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) IdentifyByCode(ctx context.Context, req *in.IdentifyByCodeRequest) (*in.UserIdentityResult, error) {
	// Validate state parameter to prevent CSRF attacks
	if req.State == "" {
		return nil, merr.New(merr.ErrBadRequest, ErrMissingStateMsg, nil)
	}

	// Use enhanced state validation with context
	stateCtx := out.StateContext{
		ClientAppID: req.ClientAppID,
		Provider:    req.Provider,
	}
	if !u.stateService.ValidateState(ctx, req.State, stateCtx) {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidStateMsg, nil)
	}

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

	// Decrypt OAuth secret
	dek, err := u.kekProvider.UnwrapDEK(ctx, oauthClient.DekWrapped(), oauthClient.DekNonce())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}

	oauthSecret, err := u.kekProvider.DecryptWithDEK(ctx, dek, oauthClient.OAuthSecretCt(), oauthClient.OAuthSecretNonce())
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}
	defer utils.ZeroBytes(oauthSecret)

	// Exchange code for access token
	accessToken, err := oauthProvider.GetAccessToken(ctx, req.OAuthCode, oauthClient.OAuthClientID().String(), oauthSecret, oauthClient.RedirectURI())
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidOAuthCodeMsg, err)
	}

	// Get user info from OAuth provider
	oauthUserInfo, err := oauthProvider.GetUserInfo(ctx, accessToken)
	if err != nil {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidTokenMsg, err)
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
