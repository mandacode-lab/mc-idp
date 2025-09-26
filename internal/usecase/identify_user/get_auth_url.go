package identifyuser

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) GetAuthURL(ctx context.Context, req *in.GetAuthURLRequest) (*in.GetAuthURLResult, error) {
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

	// Generate state for CSRF protection with enhanced context
	stateCtx := out.StateContext{
		ClientAppID: req.ClientAppID,
		Provider:    req.Provider,
	}
	state, err := u.stateService.GenerateState(ctx, stateCtx)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}

	// Generate auth URL
	authURL := oauthProvider.GetAuthURL(ctx, oauthClient.OAuthClientID().String(), oauthClient.Scopes(), oauthClient.RedirectURI(), state)

	return &in.GetAuthURLResult{
		AuthURL: authURL,
		State:   state,
	}, nil
}
