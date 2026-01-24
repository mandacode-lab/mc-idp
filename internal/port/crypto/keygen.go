package crypto

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// GeneratedKeyPair contains the generated key material for signing keys.
type GeneratedKeyPair struct {
	// KeyID is the unique identifier for the key (kid in JWT header)
	KeyID signingkey.KeyID
	// PrivateKey is the private key material (to be encrypted before storage)
	PrivateKey []byte
	// PublicKey is the public key material (for asymmetric algorithms)
	PublicKey []byte
}

// KeyGenerator generates cryptographic key pairs for JWT signing.
type KeyGenerator interface {
	// GenerateKeyPair generates a new key pair for the specified algorithm.
	// It returns the key ID, private key, and public key (for asymmetric algorithms).
	// The key ID is auto-generated (typically a UUID or random string).
	GenerateKeyPair(algorithm signingkey.KeyAlgorithm) (*GeneratedKeyPair, error)
}
