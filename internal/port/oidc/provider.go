package oidc

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

type ExchangeCodeInput struct {
	IssureURL    provider.IssuerURL
	RedirectURI  provider.RedirectURI
	ClientID     provider.ClientID
	ClientSecret *domain.SecureBytes
	Scopes       []provider.Scope
	Code         string
	CodeVerifier *string
}

type ExchangeCodeResult struct {
	Subject      userprovider.ProviderUID
	AccessToken  string
	RefreshToken *string
	IDToken      string
	Claims       map[string]any
}

type OIDCProvider interface {
	ExchangeCode(ctx context.Context, input *ExchangeCodeInput) (*ExchangeCodeResult, error)
}
