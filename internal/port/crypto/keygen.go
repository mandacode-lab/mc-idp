package crypto

import (
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
)

// GeneratedKeyPair contains the generated key material for signing keys.
type GeneratedKeyPair struct {
	// KeyID is the unique identifier for the key (kid in JWT header)
	KeyID signingkey.KeyID
	// PrivateKey is the private key material (to be encrypted before storage)
	PrivateKey []byte
	// PublicKey is the public key material (for asymmetric algorithms)
	PublicKey []byte
	// Port is the bit size of the key (e.g., 2048, 3072, 4096)
	Port int
}

// KeyGenerator generates cryptographic key pairs for JWT signing.
type KeyGenerator interface {
	Generate(algorithm signingkey.KeyAlgorithm, format signingkey.KeyFormat) (*GeneratedKeyPair, error)
}
