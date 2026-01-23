package token

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"

	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// JWKService implements tokenport.JWKService.
type JWKService struct{}

// NewJWKService creates a new JWK service.
func NewJWKService() *JWKService {
	return &JWKService{}
}

// Ensure JWKService implements tokenport.JWKService.
var _ tokenport.JWKService = (*JWKService)(nil)

// BuildJWK creates a JWK from the secret and algorithm.
// The secret is assumed to be in PEM format for RSA/EC keys.
// For asymmetric algorithms (RSA, EC), extracts the public key and returns a JWK.
// For symmetric algorithms (HMAC), returns error as public keys cannot be exposed.
func (s *JWKService) BuildJWK(
	keyID string,
	secret *domain.SecureBytes,
	algorithm signingkey.KeyAlgorithm,
) (*tokenport.JWK, error) {
	data, err := secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get secret bytes: %w", err)
	}

	// Check algorithm type
	if s.isAsymmetric(algorithm) {
		// Parse PEM and extract public key
		block, _ := pem.Decode(data)
		if block == nil {
			return nil, fmt.Errorf("failed to decode PEM block")
		}

		switch block.Type {
		case "RSA PRIVATE KEY":
			return s.buildRSAJWK(keyID, algorithm, block.Bytes)
		case "EC PRIVATE KEY":
			return s.buildECJWK(keyID, algorithm, block.Bytes)
		default:
			return nil, fmt.Errorf("unsupported PEM type: %s", block.Type)
		}
	}

	// HMAC - cannot expose public key
	return nil, fmt.Errorf("cannot build JWK for symmetric algorithm: %s", algorithm)
}

// isAsymmetric checks if the algorithm is asymmetric (RSA or EC).
func (s *JWKService) isAsymmetric(algorithm signingkey.KeyAlgorithm) bool {
	switch algorithm {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512,
		signingkey.AlgorithmES256, signingkey.AlgorithmES384, signingkey.AlgorithmES512:
		return true
	default:
		return false
	}
}

// buildRSAJWK builds a JWK from an RSA private key.
func (s *JWKService) buildRSAJWK(keyID string, algorithm signingkey.KeyAlgorithm, pemBytes []byte) (*tokenport.JWK, error) {
	key, err := x509.ParsePKCS1PrivateKey(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSA key: %w", err)
	}

	return &tokenport.JWK{
		Kty: "RSA",
		Kid: keyID,
		Alg: string(algorithm),
		Use: "sig",
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}, nil
}

// buildECJWK builds a JWK from an EC private key.
func (s *JWKService) buildECJWK(keyID string, algorithm signingkey.KeyAlgorithm, pemBytes []byte) (*tokenport.JWK, error) {
	key, err := x509.ParseECPrivateKey(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EC key: %w", err)
	}

	var crv string
	switch algorithm {
	case signingkey.AlgorithmES256:
		crv = "P-256"
	case signingkey.AlgorithmES384:
		crv = "P-384"
	case signingkey.AlgorithmES512:
		crv = "P-521"
	default:
		return nil, fmt.Errorf("unsupported EC algorithm: %s", algorithm)
	}

	return &tokenport.JWK{
		Kty: "EC",
		Kid: keyID,
		Alg: string(algorithm),
		Use: "sig",
		Crv: crv,
		X:   base64.RawURLEncoding.EncodeToString(key.PublicKey.X.Bytes()),
		Y:   base64.RawURLEncoding.EncodeToString(key.PublicKey.Y.Bytes()),
	}, nil
}
