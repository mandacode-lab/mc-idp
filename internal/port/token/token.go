package token

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/token"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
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
	Key       *signingkey.PublicKey
}

type TokenIssuer interface {
	Issue(ctx context.Context, claims token.TokenClaims, policy *tokenpolicy.TokenPolicy, key ResolvedSigningKey) (string, error)
}

type TokenVerifier interface {
	Verify(ctx context.Context, tokenType token.TokenType, key VerificationKey, token string) (token.TokenClaims, error)
}
