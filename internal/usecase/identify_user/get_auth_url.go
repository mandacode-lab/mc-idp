package identify_user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

func (u *Usecase) GetAuthURL(ctx context.Context, req *in.GetAuthURLRequest) (*in.GetAuthURLResult, error) {
	// Verify client credentials with external service
	clientResult, err := u.clientAccessSvc.VerifyClient(ctx, req.ClientAppID, req.ClientAppSecret)
	if err != nil {
		return nil, merr.New(merr.ErrNotFound, ErrClientNotFoundMsg, err)
	}

	if !clientResult.Verified {
		return nil, merr.New(merr.ErrUnauthorized, ErrInvalidClientSecretMsg, nil)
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

	// Generate state for CSRF protection
	state, err := u.stateService.GenerateState(ctx)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, ErrInternalServerMsg, err)
	}

	// Generate auth URL
	authURL := oauthProvider.GetAuthURL(ctx, oauthClient.OAuthClientID(), oauthClient.Scopes(), oauthClient.RedirectURI(), state)

	return &in.GetAuthURLResult{
		AuthURL: authURL,
		State:   state,
	}, nil
}

