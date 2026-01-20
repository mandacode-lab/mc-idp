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

type JWKService interface {
	// BuildJWK creates a JWK from the secret and algorithm.
	// The secret is assumed to be in PEM format for RSA/EC keys.
	// For asymmetric algorithms (RSA, EC), extracts the public key and returns a JWK.
	// For symmetric algorithms (HMAC), returns error as public keys cannot be exposed.
	BuildJWK(keyID string, secret *domain.SecureBytes, algorithm signingkey.KeyAlgorithm) (*JWK, error)
}

// JWKSStore manages JWK storage and retrieval with caching support.
type JWKSStore interface {
	Store(ctx context.Context, poolID pool.PoolID, keyID signingkey.KeyID, jwk *JWK) error
	Find(ctx context.Context, poolID pool.PoolID, keyID *signingkey.KeyID) ([]JWK, error)
	Delete(ctx context.Context, poolID pool.PoolID, keyID *signingkey.KeyID) error
}
