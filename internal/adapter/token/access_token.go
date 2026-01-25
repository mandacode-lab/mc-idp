package token

import (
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

type accessTokenClaims struct {
	PoolID   string   `json:"pid"`
	ClientID string   `json:"cid"`
	Roles    []string `json:"rol"`
	jwt.RegisteredClaims
}

// Issue implements [token.AccessTokenService].
func (a *AccessTokenService) Issue(signingKey tokenport.SigningKey, claims tokenport.AccessTokenClaims, policy tokenport.TokenPolicy) (string, error) {
	now := time.Now()

	audiences := make([]string, len(claims.Audience))
	for i, aud := range claims.Audience {
		audiences[i] = aud.String()
	}

	roles := make([]string, len(claims.Roles))
	for i, r := range claims.Roles {
		roles[i] = r.String()
	}

	jwtClaims := accessTokenClaims{
		PoolID:   claims.PoolID.String(),
		ClientID: claims.ClientID.String(),
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    claims.Issuer.String(),
			Subject:   claims.Subject.String(),
			Audience:  audiences,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.TTL)),
		},
	}

	signingMethod, err := convertAlgorithmToMethod(signingKey.Algorithm)
	if err != nil {
		return "", err
	}
	var key any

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

// Verify implements [token.AccessTokenService].
func (a *AccessTokenService) Verify(signingKey tokenport.SigningKey, tokenStr string) (*tokenport.AccessTokenClaims, error) {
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

	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	audiences := make([]domain.Audience, len(claims.Audience))
	for i, aud := range claims.Audience {
		a, err := domain.NewAudience(aud)
		if err != nil {
			return nil, fmt.Errorf("invalid audience: %w", err)
		}
		audiences[i] = a
	}

	roles := make([]user.Role, len(claims.Roles))
	for i, r := range claims.Roles {
		role, err := user.NewRole(r)
		if err != nil {
			return nil, fmt.Errorf("invalid role: %w", err)
		}
		roles[i] = role
	}

	issuer, err := pool.NewIssuer(claims.Issuer)
	if err != nil {
		return nil, fmt.Errorf("invalid issuer: %w", err)
	}

	subject, err := user.NewSubject(claims.Subject)
	if err != nil {
		return nil, fmt.Errorf("invalid subject: %w", err)
	}

	poolID, err := pool.NewPoolID(claims.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool ID: %w", err)
	}

	clientID, err := client.NewClientID(claims.ClientID)
	if err != nil {
		return nil, fmt.Errorf("invalid client ID: %w", err)
	}

	return &tokenport.AccessTokenClaims{
		Issuer:   issuer,
		Audience: audiences,
		Subject:  subject,
		PoolID:   poolID,
		ClientID: clientID,
		Roles:    roles,
	}, nil
}

// NewAccessTokenService creates a new access token service.
func NewAccessTokenService() *AccessTokenService {
	return &AccessTokenService{}
}

// Ensure AccessTokenService implements tokenport.AccessTokenService.
var _ tokenport.AccessTokenService = (*AccessTokenService)(nil)
