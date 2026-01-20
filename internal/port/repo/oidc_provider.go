package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type OIDCProvider struct {
	IssuerURL   string
	ClientID    string
	RedirectURI string
	Scopes      []string
	ProviderID  provider.ProviderID
}

type RawOIDCProvider struct {
	OIDCProvider
	ClientSecret string
}

type RawOIDCRepository interface {
	Create(ctx context.Context, o *RawOIDCProvider) error
	FindByProviderID(ctx context.Context, providerID provider.ProviderID) (*RawOIDCProvider, error)
	Update(ctx context.Context, o *RawOIDCProvider) error
	Delete(ctx context.Context, providerID provider.ProviderID) error
}
