package token

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	sessionport "github.com/mandacode-com/mandacode-idp/internal/port/session"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// RefreshTokenService implements tokenport.RefreshTokenService.
type RefreshTokenService struct {
	sessionStore sessionport.RefreshTokenStore
}

// NewRefreshTokenService creates a new refresh token service.
func NewRefreshTokenService(sessionStore sessionport.RefreshTokenStore) *RefreshTokenService {
	return &RefreshTokenService{
		sessionStore: sessionStore,
	}
}

// Ensure RefreshTokenService implements tokenport.RefreshTokenService.
var _ tokenport.RefreshTokenService = (*RefreshTokenService)(nil)

// Issue issues a JWT refresh token and stores the session.
func (s *RefreshTokenService) Issue(
	ctx context.Context,
	poolID pool.PoolID,
	secret *domain.SecureBytes,
	algorithm signingkey.KeyAlgorithm,
	claims tokenport.RefreshTokenClaims,
) (string, error) {
	keyBytes, err := secret.Bytes()
	if err != nil {
		return "", fmt.Errorf("failed to get secret bytes: %w", err)
	}

	key, err := parseKey(keyBytes, algorithm)
	if err != nil {
		return "", fmt.Errorf("failed to parse key: %w", err)
	}

	now := time.Now()
	expiresAt := now.Add(30 * 24 * time.Hour) // 30 days

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   string(claims.Subject),
		"cid":   string(claims.ClientID),
		"pid":   string(claims.PoolID),
		"prvid": string(claims.ProviderID),
		"iat":   now.Unix(),
		"exp":   expiresAt.Unix(),
		"nbf":   now.Unix(),
	})

	tokenString, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	// Store the session
	session := &sessionport.RefreshTokenSession{
		Token:      tokenString,
		Subject:    claims.Subject,
		ClientID:   claims.ClientID,
		PoolID:     claims.PoolID,
		ProviderID: claims.ProviderID,
		IssuedAt:   now,
		ExpiresAt:  expiresAt,
		RevokedAt:  nil,
	}

	if err := s.sessionStore.Save(ctx, session); err != nil {
		return "", fmt.Errorf("failed to store refresh token session: %w", err)
	}

	return tokenString, nil
}

// Verify verifies a JWT refresh token by checking the signature first, then the session store.
func (s *RefreshTokenService) Verify(
	ctx context.Context,
	poolID pool.PoolID,
	secret *domain.SecureBytes,
	algorithm signingkey.KeyAlgorithm,
	tokenString string,
) (*tokenport.RefreshTokenClaims, error) {
	// First, verify the token signature
	keyBytes, err := secret.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get secret bytes: %w", err)
	}

	key, err := parseKey(keyBytes, algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to parse key: %w", err)
	}

	parsedToken, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); ok {
			return key, nil
		}
		return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("token signature is invalid")
	}

	// Extract claims from the verified token
	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("failed to extract claims from token")
	}

	// Check expiration
	if exp, ok := claims["exp"].(float64); ok {
		if time.Now().Unix() > int64(exp) {
			return nil, fmt.Errorf("token has expired")
		}
	}

	// Build RefreshTokenClaims from JWT claims
	tokenClaims := &tokenport.RefreshTokenClaims{}

	if sub, ok := claims["sub"].(string); ok {
		tokenClaims.Subject = user.Subject(sub)
	}
	if cid, ok := claims["cid"].(string); ok {
		tokenClaims.ClientID = client.ClientID(cid)
	}
	if pid, ok := claims["pid"].(string); ok {
		tokenClaims.PoolID = pool.PoolID(pid)
	}
	if prvid, ok := claims["prvid"].(string); ok {
		tokenClaims.ProviderID = provider.ProviderID(prvid)
	}

	// After signature verification, check the session store
	session, err := s.sessionStore.Find(ctx, tokenString)
	if err != nil {
		return nil, fmt.Errorf("failed to find session: %w", err)
	}
	if session == nil {
		return nil, fmt.Errorf("token session not found")
	}

	// Check if token is revoked
	if session.RevokedAt != nil {
		return nil, fmt.Errorf("token has been revoked")
	}

	// Check if token is expired
	if time.Now().After(session.ExpiresAt) {
		return nil, fmt.Errorf("token has expired")
	}

	return tokenClaims, nil
}

// Revoke revokes a refresh token.
func (s *RefreshTokenService) Revoke(ctx context.Context, token string) error {
	return s.sessionStore.Revoke(ctx, token)
}

// parseKey parses the secret bytes into a signing key based on the algorithm.
func parseKey(keyBytes []byte, algorithm signingkey.KeyAlgorithm) (interface{}, error) {
	// TODO: Handle RSA and EC keys from PEM
	// For now, assume HMAC with raw bytes
	return keyBytes, nil
}
