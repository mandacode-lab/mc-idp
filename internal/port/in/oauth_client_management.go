package in

import (
	"context"

	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

type CreateOAuthClientRequest struct {
	ClientAppID   shared.ClientAppID
	Provider      shared.Provider
	OAuthClientID string
	OAuthSecret   string
	RedirectURI   string
	Scopes        []string
}

type UpdateOAuthClientRequest struct {
	ClientID    oauthclientval.ID
	OAuthSecret *string
	RedirectURI *string
	Scopes      []string
}

type GetOAuthClientRequest struct {
	ClientID oauthclientval.ID
}

type GetOAuthClientByAppIDRequest struct {
	ClientAppID shared.ClientAppID
	Provider    shared.Provider
}

type DeleteOAuthClientRequest struct {
	ClientID oauthclientval.ID
}

type RotateDekRequest struct {
	ClientID oauthclientval.ID
}

type ListOAuthClientRequest struct {
	ClientAppID *shared.ClientAppID
	Provider    *shared.Provider
	Limit       int
	Offset      int
	Order       string
}

type OAuthClientResponse struct {
	ID oauthclientval.ID
	OAuthClient
}

type ListOAuthClientResponse struct {
	Clients []*OAuthClientResponse
	Total   int
}

type OAuthClientManagementUsecase interface {
	CreateOAuthClient(ctx context.Context, req *CreateOAuthClientRequest) (*OAuthClientResponse, error)
	UpdateOAuthClient(ctx context.Context, req *UpdateOAuthClientRequest) (*OAuthClientResponse, error)
	GetOAuthClient(ctx context.Context, req *GetOAuthClientRequest) (*OAuthClientResponse, error)
	GetOAuthClientByAppID(ctx context.Context, req *GetOAuthClientByAppIDRequest) (*OAuthClientResponse, error)
	DeleteOAuthClient(ctx context.Context, req *DeleteOAuthClientRequest) error
	RotateDek(ctx context.Context, req *RotateDekRequest) (*OAuthClientResponse, error)
	ListOAuthClients(ctx context.Context, req *ListOAuthClientRequest) (*ListOAuthClientResponse, error)
}
