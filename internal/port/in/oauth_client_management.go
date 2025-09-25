package in

import (
	"context"

	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type CreateOAuthClientRequest struct {
	ClientAppID   sharedval.SSAMClientID
	Provider      sharedval.Provider
	OAuthClientID oauthclientval.OAuthClientID
	OAuthSecret   string
	RedirectURI   string
	Scopes        []string
}

type UpdateOAuthClientRequest struct {
	ClientID    oauthclientval.PublicID
	OAuthSecret *string
	RedirectURI *string
	Scopes      []string
}

type GetOAuthClientRequest struct {
	ClientID oauthclientval.PublicID
}

type GetOAuthClientByAppIDRequest struct {
	ClientAppID sharedval.SSAMClientID
	Provider    sharedval.Provider
}

type DeleteOAuthClientRequest struct {
	ClientID oauthclientval.PublicID
}

type RotateDekRequest struct {
	ClientID oauthclientval.PublicID
}

type ListOAuthClientRequest struct {
	ClientAppID *sharedval.SSAMClientID
	Provider    *sharedval.Provider
	Limit       int
	Offset      int
	Order       string
}

type OAuthClientResponse struct {
	ID oauthclientval.PublicID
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
