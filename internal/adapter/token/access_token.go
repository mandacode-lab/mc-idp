package token

import (
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// AccessTokenService implements tokenport.AccessTokenService.
type AccessTokenService struct{}

// NewAccessTokenService creates a new access token service.
func NewAccessTokenService() *AccessTokenService {
	return &AccessTokenService{}
}

// Ensure AccessTokenService implements tokenport.AccessTokenService.
var _ tokenport.AccessTokenService = (*AccessTokenService)(nil)

// Issue issues a JWT access token.
func (s *AccessTokenService) Issue(
	poolID pool.PoolID,
	secret *domain.SecureBytes,
	algorithm signingkey.KeyAlgorithm,
	claims tokenport.AccessTokenClaims,
) (string, error) {
	keyBytes, err := secret.Bytes()
	if err != nil {
		return "", fmt.Errorf("failed to get secret bytes: %w", err)
	}

	key, err := s.parseKey(keyBytes, algorithm)
	if err != nil {
		return "", fmt.Errorf("failed to parse key: %w", err)
	}

	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   string(claims.Subject),
		"aud":   audiencesToStrings(claims.Audience),
		"cid":   string(claims.ClientID),
		"pid":   string(claims.PoolID),
		"roles": rolesToStrings(claims.Roles),
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(), // TODO: make configurable
		"nbf":   now.Unix(),
	})

	tokenString, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return tokenString, nil
}

// Verify verifies a JWT access token.
func (s *AccessTokenService) Verify(
	poolID pool.PoolID,
	secret *domain.SecureBytes,
	algorithm signingkey.KeyAlgorithm,
	tokenString string,
) (*tokenport.AccessTokenClaims, error) {
	keyBytes, err := secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get secret bytes: %w", err)
	}

	key, err := s.parseKey(keyBytes, algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to parse key: %w", err)
	}

	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); ok {
			return key, nil
		}
		if _, ok := t.Method.(*jwt.SigningMethodRSA); ok {
			return key, nil
		}
		if _, ok := t.Method.(*jwt.SigningMethodECDSA); ok {
			return key, nil
		}
		return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("token is invalid or expired")
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Extract claims
	subject, ok := claims["sub"].(string)
	if !ok {
		return nil, fmt.Errorf("missing subject in token")
	}

	audienceStrs, ok := claims["aud"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("missing audience in token")
	}
	audiences := make([]domain.Audience, len(audienceStrs))
	for i, a := range audienceStrs {
		audiences[i] = domain.Audience(a.(string))
	}

	clientID, ok := claims["cid"].(string)
	if !ok {
		return nil, fmt.Errorf("missing client ID in token")
	}

	poolIDStr, ok := claims["pid"].(string)
	if !ok {
		return nil, fmt.Errorf("missing pool ID in token")
	}

	roleStrs, ok := claims["roles"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("missing roles in token")
	}
	roles := make([]user.Role, len(roleStrs))
	for i, r := range roleStrs {
		roles[i] = user.Role(r.(string))
	}

	return &tokenport.AccessTokenClaims{
		Subject:  user.Subject(subject),
		Audience: audiences,
		ClientID: client.ClientID(clientID),
		PoolID:   pool.PoolID(poolIDStr),
		Roles:    roles,
	}, nil
}

// parseKey parses the secret bytes into a signing key based on the algorithm.
func (s *AccessTokenService) parseKey(keyBytes []byte, algorithm signingkey.KeyAlgorithm) (interface{}, error) {
	// TODO: Handle RSA and EC keys from PEM
	// For now, assume HMAC with raw bytes
	return keyBytes, nil
}

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []domain.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}

// rolesToStrings converts domain roles to string slice.
func rolesToStrings(roles []user.Role) []string {
	result := make([]string, len(roles))
	for i, r := range roles {
		result[i] = string(r)
	}
	return result
}

// parseRSAKey parses PEM-encoded RSA private key.
func (s *AccessTokenService) parseRSAKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse RSA key: %w", err)
	}

	return key, nil
}

// parseECKey parses PEM-encoded EC private key.
func (s *AccessTokenService) parseECKey(pemBytes []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	key, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse EC key: %w", err)
	}

	return key, nil
}
