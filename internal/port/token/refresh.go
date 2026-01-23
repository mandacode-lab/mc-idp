package token

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type RefreshTokenClaims struct {
	Subject    user.Subject
	ClientID   client.ClientID
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
}

type RefreshTokenService interface {
	Issue(ctx context.Context, poolID pool.PoolID, secret *domain.SecureBytes, algorithm signingkey.KeyAlgorithm, claims RefreshTokenClaims) (string, error)
	Verify(ctx context.Context, poolID pool.PoolID, secret *domain.SecureBytes, algorithm signingkey.KeyAlgorithm, token string) (*RefreshTokenClaims, error)
}
