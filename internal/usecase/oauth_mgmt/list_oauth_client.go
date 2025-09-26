package oauthmgmt

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

func (uc *Usecase) ListOAuthClients(ctx context.Context, req *in.ListOAuthClientRequest) (*in.ListOAuthClientResponse, error) {
	filter := &out.OAuthClientListFilter{
		ClientAppID: req.ClientAppID,
		Provider:    req.Provider,
	}

	order := out.OAuthClientListOrderCreatedAtDesc
	if req.Order == "created_at_asc" {
		order = out.OAuthClientListOrderCreatedAtAsc
	}

	options := &out.OAuthClientListOptions{
		Limit:  req.Limit,
		Offset: req.Offset,
		Order:  order,
	}

	clients, total, err := uc.oauthClientQueryRepo.List(ctx, filter, options)
	if err != nil {
		return nil, err
	}

	clientResponses := make([]*in.OAuthClientResponse, len(clients))
	for i, client := range clients {
		clientResponses[i] = &in.OAuthClientResponse{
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
		}
	}

	return &in.ListOAuthClientResponse{
		Clients: clientResponses,
		Total:   total,
	}, nil
}
