package token

import (
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// RefreshTokenService implements tokenport.RefreshTokenService.
type RefreshTokenService struct{}

type refreshTokenClaims struct {
	jwt.RegisteredClaims
}

// Issue implements [token.RefreshTokenService].
func (r *RefreshTokenService) Issue(signingKey tokenport.SigningKey, claims tokenport.RefreshTokenClaims, policy tokenport.TokenPolicy) (string, error) {
	now := time.Now()

	jwtClaims := refreshTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.Subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.TTL)),
		},
	}

	signingMethod, err := convertAlgorithmToMethod(signingKey.Algorithm)
	if err != nil {
		return "", err
	}

	block, _ := pem.Decode(func() []byte {
		data, err := signingKey.Secret.Bytes()
		if err != nil {
			return nil
		}
		return data
	}())
	if block == nil {
		return "", fmt.Errorf("failed to decode PEM block")
	}

	var key any
	switch signingKey.Algorithm {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("failed to parse RSA private key: %w", err)
		}
		key = privateKey
	default:
		return "", fmt.Errorf("unsupported signing algorithm: %s", signingKey.Algorithm)
	}

	token := jwt.NewWithClaims(signingMethod, jwtClaims)
	signedToken, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

// Verify implements [token.RefreshTokenService].
func (r *RefreshTokenService) Verify(signingKey tokenport.SigningKey, tokenStr string) (*tokenport.RefreshTokenClaims, error) {
	block, _ := pem.Decode(func() []byte {
		data, err := signingKey.Secret.Bytes()
		if err != nil {
			return nil
		}
		return data
	}())
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	var key any
	switch signingKey.Algorithm {
	case signingkey.AlgorithmRS256, signingkey.AlgorithmRS384, signingkey.AlgorithmRS512:
		privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse RSA private key: %w", err)
		}
		key = &privateKey.PublicKey
	default:
		return nil, fmt.Errorf("unsupported signing algorithm: %s", signingKey.Algorithm)
	}

	claims := &refreshTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	subject, err := user.NewSubject(claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid subject: %w", err)
	}

	return &tokenport.RefreshTokenClaims{
		Subject: subject,
	}, nil
}

// NewRefreshTokenService creates a new refresh token service.
func NewRefreshTokenService() *RefreshTokenService {
	return &RefreshTokenService{}
}

// Ensure RefreshTokenService implements tokenport.RefreshTokenService.
var _ tokenport.RefreshTokenService = (*RefreshTokenService)(nil)
