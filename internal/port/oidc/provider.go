package oidc

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

type ExchangeCodeInput struct {
	Code         string
	RedirectURI  string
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
