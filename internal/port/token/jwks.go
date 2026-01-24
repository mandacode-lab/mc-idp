package token

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type JWK struct {
	Kty string `json:"kty"`           // Key type (e.g., "RSA", "EC", "oct")
	Use string `json:"use,omitempty"` // Key use (e.g., "sig", "enc")
	Kid string `json:"kid,omitempty"` // Key ID
	Alg string `json:"alg,omitempty"` // Algorithm (e.g., "RS256", "ES256")

	// RSA key fields
	N string `json:"n,omitempty"` // Modulus
	E string `json:"e,omitempty"` // Exponent

	// EC key fields
	Crv string `json:"crv,omitempty"` // Curve (e.g., "P-256")
	X   string `json:"x,omitempty"`   // X coordinate
	Y   string `json:"y,omitempty"`   // Y coordinate

	// Additional fields can be added as needed
	KeyOps []string `json:"key_ops,omitempty"`
}

type SigningKeyForJWK struct {
	KeyID     signingkey.KeyID
	Algorithm signingkey.KeyAlgorithm
	Secret    *domain.SecureBytes
}

type JWKService interface {
	BuildJWK(signingKey SigningKeyForJWK) (*JWK, error)
}

// JWKStore manages JWK storage and retrieval with caching support.
// Stores JWKS per pool for efficient retrieval.
type JWKStore interface {
	Set(ctx context.Context, poolID pool.PoolID, jwks []JWK) error
	Get(ctx context.Context, poolID pool.PoolID) ([]JWK, error)
	Del(ctx context.Context, poolID pool.PoolID) error
}
