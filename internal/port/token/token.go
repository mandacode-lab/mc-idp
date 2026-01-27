package token

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

// Key types for token operations

type ResolvedSigningKey struct {
	KeyID     signingkey.KeyID
	Algorithm signingkey.KeyAlgorithm
	Secret    *domain.SecureBytes
}

type VerificationKey struct {
	KeyID     signingkey.KeyID
	Algorithm signingkey.KeyAlgorithm
	Key       signingkey.PublicKey
}

// Access Token

type AccessTokenClaims struct {
	Issuer   pool.Issuer
	Subject  user.Subject
	PoolID   pool.PoolID
	ClientID client.ClientID
	Audience []domain.Audience
	Roles    []user.Role
}

type AccessTokenIssuer interface {
	Issue(claims AccessTokenClaims, policy *tokenpolicy.TokenPolicy, key ResolvedSigningKey) (string, error)
}

type AccessTokenVerifier interface {
	Verify(token string, key VerificationKey) (*AccessTokenClaims, error)
}

// Refresh Token

type RefreshTokenClaims struct {
	Subject user.Subject
}

type RefreshTokenIssuer interface {
	Issue(claims RefreshTokenClaims, policy *tokenpolicy.TokenPolicy, key ResolvedSigningKey) (string, error)
}

type RefreshTokenVerifier interface {
	Verify(token string, key VerificationKey) (*RefreshTokenClaims, error)
}

// ID Token

type IDTokenClaims struct {
	Issuer   pool.Issuer
	Subject  user.Subject
	PoolID   pool.PoolID
	ClientID client.ClientID
	Audience []domain.Audience
}

type IDTokenIssuer interface {
	Issue(claims IDTokenClaims, policy *tokenpolicy.TokenPolicy, key ResolvedSigningKey) (string, error)
}

type IDTokenVerifier interface {
	Verify(token string, key VerificationKey) (*IDTokenClaims, error)
}
