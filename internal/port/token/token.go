package token

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type TokenPolicy struct {
	TTL time.Duration
}

type SigningKey struct {
	Algorithm signingkey.KeyAlgorithm
	Secret    *domain.SecureBytes
}

type AccessTokenClaims struct {
	Issuer   pool.Issuer
	Audience []domain.Audience
	Subject  user.Subject
	PoolID   pool.PoolID
	ClientID client.ClientID
	Roles    []user.Role
}

type AccessTokenService interface {
	Issue(signingKey SigningKey, claims AccessTokenClaims, policy TokenPolicy) (string, error)
	Verify(signingKey SigningKey, token string) (*AccessTokenClaims, error)
}

type RefreshTokenClaims struct {
	Subject user.Subject
}

type RefreshTokenService interface {
	Issue(signingKey SigningKey, claims RefreshTokenClaims, policy TokenPolicy) (string, error)
	Verify(signingKey SigningKey, token string) (*RefreshTokenClaims, error)
}
