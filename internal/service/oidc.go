package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type CreateOIDCProviderCmd struct {
	ProviderID   string
	IssuerURL    string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
}

type CreateOIDCProviderResult struct {
	ProviderID string
}

type GetOIDCProviderCmd struct {
	ProviderID string
}

type GetOIDCProviderResult struct {
	OIDCProvider *oidc.OIDCProvider
}

type UpdateOIDCProviderCmd struct {
	ProviderID   string
	IssuerURL    *string
	ClientID     *string
	ClientSecret *string
	RedirectURI  *string
	Scopes       []string
}

type UpdateOIDCProviderResult struct {
	OIDCProvider *oidc.OIDCProvider
}

type DeleteOIDCProviderCmd struct {
	ProviderID string
}

type DeleteOIDCProviderResult struct {
	Success bool
}

type OIDCProviderService interface {
	CreateOIDCProvider(ctx context.Context, input CreateOIDCProviderCmd) (*CreateOIDCProviderResult, error)
	GetOIDCProvider(ctx context.Context, input GetOIDCProviderCmd) (*GetOIDCProviderResult, error)
	UpdateOIDCProvider(ctx context.Context, input UpdateOIDCProviderCmd) (*UpdateOIDCProviderResult, error)
	DeleteOIDCProvider(ctx context.Context, input DeleteOIDCProviderCmd) (*DeleteOIDCProviderResult, error)
}
