package token

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// Helper functions

func algorithmToSigningMethod(alg signingkey.KeyAlgorithm) (jwt.SigningMethod, error) {
	switch alg {
	case signingkey.AlgorithmRS256:
		return jwt.SigningMethodRS256, nil
	case signingkey.AlgorithmRS384:
		return jwt.SigningMethodRS384, nil
	case signingkey.AlgorithmRS512:
		return jwt.SigningMethodRS512, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}
}

func parsePrivateKey(secret *domain.SecureBytes, alg signingkey.KeyAlgorithm) (*rsa.PrivateKey, error) {
	data, err := secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to read secret: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	switch alg {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			// Try PKCS8 format
			key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
			}
			rsaKey, ok := key.(*rsa.PrivateKey)
			if !ok {
				return nil, fmt.Errorf("key is not RSA private key")
			}
			return rsaKey, nil
		}
		return privateKey, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}
}

func parsePublicKey(key signingkey.PublicKey, alg signingkey.KeyAlgorithm) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(key.Bytes())
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	switch alg {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
		if err != nil {
			// Try PKIX format
			pub, err := x509.ParsePKIXPublicKey(block.Bytes)
			if err != nil {
				return nil, fmt.Errorf("failed to parse RSA public key: %w", err)
			}
			rsaKey, ok := pub.(*rsa.PublicKey)
			if !ok {
				return nil, fmt.Errorf("key is not RSA public key")
			}
			return rsaKey, nil
		}
		return publicKey, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}
}
