package jwk

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math/big"

	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	jwkport "github.com/mandacode-com/mandacode-idp/internal/port/jwk"
)

// jwkParser implements jwkport.JWKParser.
type jwkParser struct{}

func NewJWKParser() jwkport.JWKParser {
	return &jwkParser{}
}

func (p *jwkParser) Parse(jwk jwkport.JWK) (*signingkey.PublicKey, error) {
	switch jwk.Kty {
	case "RSA":
		return p.parseRSA(jwk)
	default:
		return nil, fmt.Errorf("unsupported key type: %s", jwk.Kty)
	}
}

func (p *jwkParser) parseRSA(jwk jwkport.JWK) (*signingkey.PublicKey, error) {
	// Decode modulus (N)
	nBytes, err := base64.RawURLEncoding.DecodeString(jwk.N)
	if err != nil {
		return nil, fmt.Errorf("failed to decode modulus: %w", err)
	}
	n := new(big.Int).SetBytes(nBytes)

	// Decode exponent (E)
	eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
	if err != nil {
		return nil, fmt.Errorf("failed to decode exponent: %w", err)
	}
	e := bytesToInt(eBytes)

	rsaKey := &rsa.PublicKey{
		N: n,
		E: e,
	}

	// Encode to PEM format
	derBytes, err := x509.MarshalPKIXPublicKey(rsaKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}

	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: derBytes,
	}
	pemBytes := pem.EncodeToMemory(pemBlock)

	publicKey, err := signingkey.NewPublicKey(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to create public key: %w", err)
	}

	return &publicKey, nil
}

func bytesToInt(b []byte) int {
	result := 0
	for _, v := range b {
		result = result<<8 + int(v)
	}
	return result
}
