package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type CreateOIDCProviderCmd struct {
	Name         provider.ProviderName
	IssuerURL    provider.IssuerURL
	ClientID     provider.ClientID
	ClientSecret provider.EncryptedClientSecret
	RedirectURI  provider.RedirectURI
	Scopes       []provider.Scope
}

type CreateOIDCProviderResult struct {
	ProviderID provider.ProviderID
}

type GetOIDCProviderCmd struct {
	ProviderID provider.ProviderID
}

type GetOIDCProviderResult struct {
	IssuerURL   provider.IssuerURL
	ClientID    provider.ClientID
	RedirectURI provider.RedirectURI
	Scopes      []provider.Scope
}

type UpdateOIDCProviderCmd struct {
	ProviderID   provider.ProviderID
	IssuerURL    *provider.IssuerURL
	ClientID     *provider.ClientID
	ClientSecret *provider.EncryptedClientSecret
	RedirectURI  *provider.RedirectURI
	Scopes       []provider.Scope
}

type DeleteOIDCProviderCmd struct {
	ProviderID provider.ProviderID
}

type OIDCProviderService interface {
	CreateOIDCProvider(ctx context.Context, input CreateOIDCProviderCmd) (*CreateOIDCProviderResult, error)
	GetOIDCProvider(ctx context.Context, input GetOIDCProviderCmd) (*GetOIDCProviderResult, error)
	UpdateOIDCProvider(ctx context.Context, input UpdateOIDCProviderCmd) error
	DeleteOIDCProvider(ctx context.Context, input DeleteOIDCProviderCmd) error
}
