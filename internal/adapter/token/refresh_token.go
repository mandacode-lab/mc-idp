package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

type refreshTokenClaims struct {
	jwt.RegisteredClaims
}

// RefreshTokenIssuer implements tokenport.RefreshTokenIssuer.
type RefreshTokenIssuer struct{}

func NewRefreshTokenIssuer() *RefreshTokenIssuer {
	return &RefreshTokenIssuer{}
}

func (r *RefreshTokenIssuer) Issue(
	claims tokenport.RefreshTokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
	now := time.Now()

	jwtClaims := refreshTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   claims.Subject.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(policy.Duration())),
		},
	}

	signingMethod, err := algorithmToSigningMethod(key.Algorithm)
	if err != nil {
		return "", err
	}

	privateKey, err := parsePrivateKey(key.Secret, key.Algorithm)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(signingMethod, jwtClaims)
	token.Header["kid"] = key.KeyID.String()

	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

var _ tokenport.RefreshTokenIssuer = (*RefreshTokenIssuer)(nil)

// RefreshTokenVerifier implements tokenport.RefreshTokenVerifier.
type RefreshTokenVerifier struct{}

func NewRefreshTokenVerifier() *RefreshTokenVerifier {
	return &RefreshTokenVerifier{}
}

func (r *RefreshTokenVerifier) Verify(
	tokenStr string,
	key tokenport.VerificationKey,
) (*tokenport.RefreshTokenClaims, error) {
	publicKey, err := parsePublicKey(key.Key, key.Algorithm)
	if err != nil {
		return nil, err
	}

	claims := &refreshTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return publicKey, nil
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

var _ tokenport.RefreshTokenVerifier = (*RefreshTokenVerifier)(nil)
