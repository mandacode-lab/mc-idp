package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthCmd struct {
	ClientID     client.ClientID
	PoolID       pool.PoolID
	ProviderName provider.ProviderName
	CodeVerifier string
	RedirectURI  string
}

type InitOIDCAuthResult struct {
	State string
	Nonce string
}

type CompleteOIDCAuthCmd struct {
	ClientID client.ClientID
	State    string
	Code     string
}

type CompleteOIDCAuthResult struct {
	AccessToken  string
	RefreshToken string
}

type OIDCAuthService interface {
	InitializeAuth(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
	CompleteAuth(ctx context.Context, cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error)
}
