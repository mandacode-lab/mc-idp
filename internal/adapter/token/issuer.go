package token

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-lab/mc-idp/internal/domain/token"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	tokenport "github.com/mandacode-lab/mc-idp/internal/port/token"
)

// issuer implements tokenport.TokenIssuer.
type issuer struct{}

func NewIssuer() tokenport.TokenIssuer {
	return &issuer{}
}

// Issue implements tokenport.TokenIssuer.
func (i *issuer) Issue(
	ctx context.Context,
	claims token.TokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
	switch c := claims.(type) {
	case token.AccessTokenClaims:
		return i.issueAccessToken(c, policy, key)
	case token.RefreshTokenClaims:
		return i.issueRefreshToken(c, policy, key)
	case token.IDTokenClaims:
		return i.issueIDToken(c, policy, key)
	default:
		return "", fmt.Errorf("unsupported claims type: %T", claims)
	}
}

func (i *issuer) issueAccessToken(
	claims token.AccessTokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
	now := time.Now()

	audiences := make([]string, len(claims.Audience))
	for idx, aud := range claims.Audience {
		audiences[idx] = aud.String()
	}

	tokenClaims := jwtAccessTokenClaims{
		PoolID:   claims.PoolID.String(),
		ClientID: claims.ClientID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    claims.Issuer.String(),
			Subject:   claims.Subject.String(),
			Audience:  audiences,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.Duration())),
		},
	}

	return i.signJWT(tokenClaims, key)
}

func (i *issuer) issueRefreshToken(
	claims token.RefreshTokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
	now := time.Now()

	tokenClaims := jwtRefreshTokenClaims{
		SessionID: claims.SessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.Subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.Duration())),
		},
	}

	return i.signJWT(tokenClaims, key)
}

func (i *issuer) issueIDToken(
	claims token.IDTokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
	now := time.Now()

	audiences := make([]string, len(claims.Audience))
	for idx, aud := range claims.Audience {
		audiences[idx] = aud.String()
	}

	tokenClaims := jwtIDTokenClaims{
		PoolID:   claims.PoolID.String(),
		ClientID: claims.ClientID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    claims.Issuer.String(),
			Subject:   claims.Subject.String(),
			Audience:  audiences,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.Duration())),
		},
	}

	return i.signJWT(tokenClaims, key)
}

func (i *issuer) signJWT(claims jwt.Claims, key tokenport.ResolvedSigningKey) (string, error) {
	signingMethod, err := algorithmToSigningMethod(key.Algorithm)
	if err != nil {
		return "", err
	}

	privateKey, err := parsePrivateKey(key.Secret, key.Algorithm)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(signingMethod, claims)
	token.Header["kid"] = key.KeyID.String()

	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}
