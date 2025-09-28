package in

import (
	"context"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type CreateOAuthClientRequest struct {
	ClientAppID   string
	Provider      vo.Provider
	OAuthClientID string
	OAuthSecret   string
	RedirectURI   string
	Scopes        []string
}

type UpdateOAuthClientRequest struct {
	ClientID    vo.OAuthClientPublicID
	OAuthSecret *string
	RedirectURI *string
	Scopes      []string
}

type GetOAuthClientRequest struct {
	ClientID vo.OAuthClientPublicID
}

type GetOAuthClientByAppIDRequest struct {
	ClientAppID string
	Provider    vo.Provider
}

type DeleteOAuthClientRequest struct {
	ClientID vo.OAuthClientPublicID
}

type RotateDekRequest struct {
	ClientID vo.OAuthClientPublicID
}

type ListOAuthClientRequest struct {
	ClientAppID *string
	Provider    *vo.Provider
	Limit       int
	Offset      int
	Order       string
}

type OAuthClientResponse struct {
	ID vo.OAuthClientPublicID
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
