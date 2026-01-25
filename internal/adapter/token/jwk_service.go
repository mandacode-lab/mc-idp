package token

import (
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"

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

// BuildJWK creates a JWK from the signing key.
// For asymmetric algorithms (RSA), extracts the public key and returns a JWK.
func (s *JWKService) BuildJWK(signingKey tokenport.SigningKeyForJWK) (*tokenport.JWK, error) {
	data, err := signingKey.Secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get secret bytes: %w", err)
	}

	block, _ := pem.Decode(data)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	switch block.Type {
	case "RSA PRIVATE KEY":
		return s.buildRSAJWK(signingKey.KeyID.String(), signingKey.Algorithm, block.Bytes)
	default:
		return nil, fmt.Errorf("unsupported PEM type: %s", block.Type)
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
		Alg: algorithm.String(),
		Use: "sig",
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}, nil
}
