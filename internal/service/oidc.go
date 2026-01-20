package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type CreateOIDCProviderCmd struct {
	ProviderID   provider.ProviderID
	IssuerURL    string
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Scopes       []string
}

type CreateOIDCProviderResult struct {
	ProviderID provider.ProviderID
}

type GetOIDCProviderCmd struct {
	ProviderID provider.ProviderID
}

type GetOIDCProviderResult struct {
	IssuerURL   string
	ClientID    string
	RedirectURI string
	Scopes      []string
}

type UpdateOIDCProviderCmd struct {
	ProviderID   provider.ProviderID
	IssuerURL    *string
	ClientID     *string
	ClientSecret *string
	RedirectURI  *string
	Scopes       []string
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
