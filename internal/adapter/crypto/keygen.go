package crypto

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/google/uuid"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/port/crypto"
)

// keyGenerator implements crypto.KeyGenerator for JWT signing key generation.
type keyGenerator struct{}

// NewKeyGenerator creates a new key generator.
func NewKeyGenerator() crypto.KeyGenerator {
	return &keyGenerator{}
}

// Generate generates a new key pair for the specified algorithm and format.
func (g *keyGenerator) Generate(algorithm signingkey.KeyAlgorithm, format signingkey.KeyFormat) (*crypto.GeneratedKeyPair, error) {
	keyID, err := g.generateKeyID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key ID: %w", err)
	}

	switch algorithm {
	case signingkey.AlgorithmRS256:
		return g.generateRSAKeyPair(keyID, 2048, format)
	case signingkey.AlgorithmRS384:
		return g.generateRSAKeyPair(keyID, 3072, format)
	case signingkey.AlgorithmRS512:
		return g.generateRSAKeyPair(keyID, 4096, format)
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}
}

// generateKeyID generates a unique key ID (kid) for JWT header.
func (g *keyGenerator) generateKeyID() (signingkey.KeyID, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return signingkey.KeyID(id.String()), nil
}

// generateRSAKeyPair generates an RSA key pair with the specified bit size.
func (g *keyGenerator) generateRSAKeyPair(keyID signingkey.KeyID, bits int, format signingkey.KeyFormat) (*crypto.GeneratedKeyPair, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	// Encode private key to PKCS#8 DER format
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	// Encode public key to DER format first
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	var publicKey []byte
	switch format {
	case signingkey.KeyFormatPEM:
		publicKey = pem.EncodeToMemory(&pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: pubKeyBytes,
		})
	case signingkey.KeyFormatDER:
		publicKey = pubKeyBytes
	}

	return &crypto.GeneratedKeyPair{
		KeyID:      keyID,
		PrivateKey: privateKeyBytes,
		PublicKey:  publicKey,
		Port:       bits,
	}, nil
}
