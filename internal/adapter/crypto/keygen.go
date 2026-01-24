package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"fmt"

	"github.com/google/uuid"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/crypto"
)

// KeyGenerator implements crypto.KeyGenerator for JWT signing key generation.
type KeyGenerator struct{}

// NewKeyGenerator creates a new key generator.
func NewKeyGenerator() *KeyGenerator {
	return &KeyGenerator{}
}

// Ensure KeyGenerator implements crypto.KeyGenerator.
var _ crypto.KeyGenerator = (*KeyGenerator)(nil)

// GenerateKeyPair generates a new key pair for the specified algorithm.
func (g *KeyGenerator) GenerateKeyPair(algorithm signingkey.KeyAlgorithm) (*crypto.GeneratedKeyPair, error) {
	keyID, err := g.generateKeyID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key ID: %w", err)
	}

	switch algorithm {
	case signingkey.AlgorithmRS256:
		return g.generateRSAKeyPair(keyID, 2048)
	case signingkey.AlgorithmRS384:
		return g.generateRSAKeyPair(keyID, 3072)
	case signingkey.AlgorithmRS512:
		return g.generateRSAKeyPair(keyID, 4096)
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}
}

// generateKeyID generates a unique key ID (kid) for JWT header.
func (g *KeyGenerator) generateKeyID() (signingkey.KeyID, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return signingkey.KeyID(id.String()), nil
}

// generateRSAKeyPair generates an RSA key pair with the specified bit size.
func (g *KeyGenerator) generateRSAKeyPair(keyID signingkey.KeyID, bits int) (*crypto.GeneratedKeyPair, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Encode private key to PKCS#8 DER format
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	// Encode public key to PKIX DER format
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	return &crypto.GeneratedKeyPair{
		KeyID:      keyID,
		PrivateKey: privateKeyBytes,
		PublicKey:  publicKeyBytes,
	}, nil
}
