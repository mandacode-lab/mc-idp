package service

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthCmd struct {
	PoolID       pool.PoolID
	ProviderName provider.ProviderName
	CodeVerifier string
	RedirectURI  string
}

type InitOIDCAuthResult struct {
	State               string
	Nonce               string
	CodeChallengeMethod string
}

type CompleteOIDCAuthCmd struct {
	State string
	Code  string
}

type CompleteOIDCAuthResult struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	TokenType    string
}

type OIDCAuthService interface {
	InitializeAuth(cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
	CompleteAuth(cmd CompleteOIDCAuthCmd) (*CompleteOIDCAuthResult, error)
}
