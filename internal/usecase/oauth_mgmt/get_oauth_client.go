package oauthmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

func (uc *Usecase) GetOAuthClient(ctx context.Context, req *in.GetOAuthClientRequest) (*in.OAuthClientResponse, error) {
	client, err := uc.oauthClientQueryRepo.FindByPublicID(ctx, req.ClientID)
	if err != nil {
		return nil, err
	}

	return &in.OAuthClientResponse{
		ID: client.PublicID(),
		OAuthClient: in.OAuthClient{
			ClientAppID:   client.SSAMClientID(),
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
		ID: client.PublicID(),
		OAuthClient: in.OAuthClient{
			ClientAppID:   client.SSAMClientID(),
			Provider:      client.Provider(),
			OAuthClientID: client.OAuthClientID(),
			RedirectURI:   client.RedirectURI(),
			Scopes:        client.Scopes(),
			CreatedAt:     client.CreatedAt(),
			UpdatedAt:     client.UpdatedAt(),
		},
	}, nil
}
