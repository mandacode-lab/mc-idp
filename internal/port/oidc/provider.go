package oidc

import "context"

type ExchangeCodeInput struct {
	Code         string
	RedirectURI  string
	CodeVerifier *string
}

type ExchangeCodeResult struct {
	AccessToken  string
	RefreshToken *string
	IDToken      string
	Claims       map[string]any
}

type OIDCProvider interface {
	ExchangeCode(ctx context.Context, input *ExchangeCodeInput) (*ExchangeCodeResult, error)
}
