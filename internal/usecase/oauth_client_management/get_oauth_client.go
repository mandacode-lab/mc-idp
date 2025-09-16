package oauth_client_management

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

func (uc *Usecase) GetOAuthClient(ctx context.Context, req *in.GetOAuthClientRequest) (*in.OAuthClientResponse, error) {
	client, err := uc.oauthClientQueryRepo.FindByID(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}

	return &in.OAuthClientResponse{
		ID: client.ID(),
		OAuthClient: in.OAuthClient{
			ClientAppID:   client.ClientAppID(),
			Provider:      client.Provider(),
			OAuthClientID: client.OAuthClientID(),
			RedirectURI:   client.RedirectURI(),
			Scopes:        client.Scopes(),
			CreatedAt:     client.CreatedAt(),
			UpdatedAt:     client.UpdatedAt(),
		},
	}, nil
}

func (uc *Usecase) GetOAuthClientByAppID(ctx context.Context, req *in.GetOAuthClientByAppIDRequest) (*in.OAuthClientResponse, error) {
	client, err := uc.oauthClientQueryRepo.FindByClientAppIDAndProvider(ctx, req.ClientAppID, req.Provider)
	if err != nil {
		return nil, err
	}

	return &in.OAuthClientResponse{
		ID: client.ID(),
		OAuthClient: in.OAuthClient{
			ClientAppID:   client.ClientAppID(),
			Provider:      client.Provider(),
			OAuthClientID: client.OAuthClientID(),
			RedirectURI:   client.RedirectURI(),
			Scopes:        client.Scopes(),
			CreatedAt:     client.CreatedAt(),
			UpdatedAt:     client.UpdatedAt(),
		},
	}, nil
}
