package token

import (
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// algorithmToSigningMethod converts a signing key algorithm to a JWT signing method.
func algorithmToSigningMethod(algorithm signingkey.KeyAlgorithm) (jwt.SigningMethod, error) {
	switch algorithm {
	case signingkey.AlgorithmRS256:
		return jwt.SigningMethodRS256, nil
	case signingkey.AlgorithmRS384:
		return jwt.SigningMethodRS384, nil
	case signingkey.AlgorithmRS512:
		return jwt.SigningMethodRS512, nil
	default:
		return nil, fmt.Errorf("unsupported signing algorithm: %s", algorithm)
	}
}

// parsePrivateKey parses a private key from SecureBytes based on the algorithm.
func parsePrivateKey(secret *domain.SecureBytes, algorithm signingkey.KeyAlgorithm) (any, error) {
	bytes, err := secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to read secret: %w", err)
	}
	defer func() {
		// Clear sensitive data after use
		for i := range bytes {
			bytes[i] = 0
		}
	}()

	switch algorithm {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		key, err := jwt.ParseRSAPrivateKeyFromPEM(bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
		}
		return key, nil

	default:
		return nil, fmt.Errorf("unsupported algorithm for private key parsing: %s", algorithm)
	}
}

// parsePublicKey parses a public key from *signingkey.PublicKey based on the algorithm.
func parsePublicKey(key *signingkey.PublicKey, algorithm signingkey.KeyAlgorithm) (any, error) {
	if key == nil {
		return nil, errors.New("public key is nil")
	}

	switch algorithm {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		// Parse the DER-encoded public key
		pubKey, err := x509.ParsePKIXPublicKey(key.Bytes())
		if err != nil {
			return nil, fmt.Errorf("failed to parse RSA public key: %w", err)
		}
		rsaKey, ok := pubKey.(*rsa.PublicKey)
		if !ok {
			return nil, errors.New("parsed key is not an RSA public key")
		}
		return rsaKey, nil

	default:
		return nil, fmt.Errorf("unsupported algorithm for public key parsing: %s", algorithm)
	}
}
