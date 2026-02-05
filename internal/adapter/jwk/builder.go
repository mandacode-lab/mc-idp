package jwk

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"

	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	jwkport "github.com/mandacode-lab/mc-idp/internal/port/jwk"
)

// jwkBuilder implements jwkport.JWKBuilder.
type jwkBuilder struct{}

func NewJWKBuilder() jwkport.JWKBuilder {
	return &jwkBuilder{}
}

func (b *jwkBuilder) Build(key *signingkey.SigningKey) (jwkport.JWK, error) {
	if key.Public() == nil {
		return jwkport.JWK{}, fmt.Errorf("signing key has no public key")
	}

	publicKey, err := parsePublicKeyFromBytes(key.Public().Bytes(), key.Format(), key.Algorithm())
	if err != nil {
		return jwkport.JWK{}, err
	}

	return buildJWKFromRSAPublicKey(publicKey, key.KID(), key.Algorithm())
}

func (b *jwkBuilder) BuildSet(keys []*signingkey.SigningKey) ([]jwkport.JWK, error) {
	jwks := make([]jwkport.JWK, 0, len(keys))
	for _, key := range keys {
		jwk, err := b.Build(key)
		if err != nil {
			// Skip keys that can't be converted (e.g., HMAC keys)
			continue
		}
		jwks = append(jwks, jwk)
	}
	return jwks, nil
}

func parsePublicKeyFromBytes(data []byte, format signingkey.KeyFormat, alg signingkey.KeyAlgorithm) (*rsa.PublicKey, error) {
	switch format {
	case signingkey.KeyFormatPEM:
		// PEM format - decode PEM block first
		block, _ := pem.Decode(data)
		if block == nil {
			return nil, fmt.Errorf("failed to decode PEM block")
		}
		return parseRSAPublicKey(block.Bytes, alg)
	case signingkey.KeyFormatDER:
		// DER format - use bytes directly
		return parseRSAPublicKey(data, alg)
	default:
		return nil, fmt.Errorf("unsupported key format: %s", format)
	}
}

func parseRSAPublicKey(data []byte, alg signingkey.KeyAlgorithm) (*rsa.PublicKey, error) {
	switch alg {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		// Try PKCS1 format first
		publicKey, err := x509.ParsePKCS1PublicKey(data)
		if err == nil {
			return publicKey, nil
		}

		// Try PKIX format
		pub, err := x509.ParsePKIXPublicKey(data)
		if err != nil {
			return nil, fmt.Errorf("failed to parse RSA public key: %w", err)
		}
		rsaKey, ok := pub.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("key is not RSA public key")
		}
		return rsaKey, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", alg)
	}
}

func buildJWKFromRSAPublicKey(key *rsa.PublicKey, kid signingkey.KeyID, alg signingkey.KeyAlgorithm) (jwkport.JWK, error) {
	// Encode modulus (N)
	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())

	// Encode exponent (E)
	e := base64.RawURLEncoding.EncodeToString(bigIntToBytes(key.E))

	return jwkport.JWK{
		Kty:    "RSA",
		Use:    "sig",
		Kid:    kid,
		Alg:    alg,
		N:      n,
		E:      e,
		KeyOps: []string{"verify"},
	}, nil
}

func bigIntToBytes(i int) []byte {
	if i == 0 {
		return []byte{0}
	}
	var result []byte
	for i > 0 {
		result = append([]byte{byte(i & 0xff)}, result...)
		i >>= 8
	}
	return result
}
