package jwk

import "github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"

type JWK struct {
	Kty string // Key type (e.g., "RSA", "EC", "oct")
	Use string // Key use (e.g., "sig", "enc")
	Kid signingkey.KeyID
	Alg signingkey.KeyAlgorithm

	// RSA key fields
	N string // Modulus
	E string // Exponent

	// EC key fields
	Crv string // Curve (e.g., "P-256")
	X   string // X coordinate
	Y   string // Y coordinate

	KeyOps []string
}

type JWKBuilder interface {
	Build(*signingkey.SigningKey) (JWK, error)
	BuildSet([]*signingkey.SigningKey) ([]JWK, error)
}

type JWKParser interface {
	Parse(jwk JWK) (*signingkey.PublicKey, error)
}
