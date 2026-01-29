package token

import (
	"context"
	"fmt"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/token"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

// verifier implements tokenport.TokenVerifier.
type verifier struct{}

func NewVerifier() tokenport.TokenVerifier {
	return &verifier{}
}

// Verify implements tokenport.TokenVerifier.
func (v *verifier) Verify(
	ctx context.Context,
	tokenType token.TokenType,
	key tokenport.VerificationKey,
	tokenString string,
) (token.TokenClaims, error) {
	publicKey, err := ParsePublicKey(key.Key, key.Algorithm)
	if err != nil {
		return nil, err
	}

	switch tokenType {
	case token.TokenTypeAccess:
		return v.parseAccessTokenClaims(tokenString, publicKey)
	case token.TokenTypeRefresh:
		return v.parseRefreshTokenClaims(tokenString, publicKey)
	case token.TokenTypeIDToken:
		return v.parseIDTokenClaims(tokenString, publicKey)
	case token.TokenTypePending:
		claims, err := v.parseRefreshTokenClaims(tokenString, publicKey)
		if err != nil {
			return nil, err
		}
		return token.PendingTokenClaims{Subject: claims.Subject}, nil
	default:
		return nil, fmt.Errorf("unsupported token type: %s", tokenType)
	}
}

func (v *verifier) parseAccessTokenClaims(tokenString string, publicKey interface{}) (token.AccessTokenClaims, error) {
	claims := &jwtAccessTokenClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return publicKey, nil
	})
	if err != nil {
		return token.AccessTokenClaims{}, fmt.Errorf("failed to parse access token: %w", err)
	}
	if !parsedToken.Valid {
		return token.AccessTokenClaims{}, fmt.Errorf("invalid access token")
	}

	audiences := make([]client.Audience, len(claims.Audience))
	for idx, aud := range claims.Audience {
		a, err := client.NewAudience(aud)
		if err != nil {
			return token.AccessTokenClaims{}, fmt.Errorf("invalid audience: %w", err)
		}
		audiences[idx] = a
	}

	issuer, err := pool.NewIssuer(claims.Issuer)
	if err != nil {
		return token.AccessTokenClaims{}, fmt.Errorf("invalid issuer: %w", err)
	}

	subject, err := user.NewSubject(claims.Subject)
	if err != nil {
		return token.AccessTokenClaims{}, fmt.Errorf("invalid subject: %w", err)
	}

	poolID, err := pool.NewPoolID(claims.PoolID)
	if err != nil {
		return token.AccessTokenClaims{}, fmt.Errorf("invalid pool ID: %w", err)
	}

	clientID, err := client.NewClientID(claims.ClientID)
	if err != nil {
		return token.AccessTokenClaims{}, fmt.Errorf("invalid client ID: %w", err)
	}

	return token.AccessTokenClaims{
		Issuer:   issuer,
		Subject:  subject,
		PoolID:   poolID,
		ClientID: clientID,
		Audience: audiences,
	}, nil
}

func (v *verifier) parseRefreshTokenClaims(tokenString string, publicKey interface{}) (token.RefreshTokenClaims, error) {
	claims := &jwtRefreshTokenClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return publicKey, nil
	})
	if err != nil {
		return token.RefreshTokenClaims{}, fmt.Errorf("failed to parse refresh token: %w", err)
	}
	if !parsedToken.Valid {
		return token.RefreshTokenClaims{}, fmt.Errorf("invalid refresh token")
	}

	subject, err := user.NewSubject(claims.Subject)
	if err != nil {
		return token.RefreshTokenClaims{}, fmt.Errorf("invalid subject: %w", err)
	}

	return token.RefreshTokenClaims{
		Subject: subject,
	}, nil
}

func (v *verifier) parseIDTokenClaims(tokenString string, publicKey interface{}) (token.IDTokenClaims, error) {
	claims := &jwtIDTokenClaims{}
	parsedToken, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (interface{}, error) {
		return publicKey, nil
	})
	if err != nil {
		return token.IDTokenClaims{}, fmt.Errorf("failed to parse ID token: %w", err)
	}
	if !parsedToken.Valid {
		return token.IDTokenClaims{}, fmt.Errorf("invalid ID token")
	}

	audiences := make([]client.Audience, len(claims.Audience))
	for idx, aud := range claims.Audience {
		a, err := client.NewAudience(aud)
		if err != nil {
			return token.IDTokenClaims{}, fmt.Errorf("invalid audience: %w", err)
		}
		audiences[idx] = a
	}

	issuer, err := pool.NewIssuer(claims.Issuer)
	if err != nil {
		return token.IDTokenClaims{}, fmt.Errorf("invalid issuer: %w", err)
	}

	subject, err := user.NewSubject(claims.Subject)
	if err != nil {
		return token.IDTokenClaims{}, fmt.Errorf("invalid subject: %w", err)
	}

	poolID, err := pool.NewPoolID(claims.PoolID)
	if err != nil {
		return token.IDTokenClaims{}, fmt.Errorf("invalid pool ID: %w", err)
	}

	clientID, err := client.NewClientID(claims.ClientID)
	if err != nil {
		return token.IDTokenClaims{}, fmt.Errorf("invalid client ID: %w", err)
	}

	return token.IDTokenClaims{
		Issuer:   issuer,
		Subject:  subject,
		PoolID:   poolID,
		ClientID: clientID,
		Audience: audiences,
	}, nil
}
