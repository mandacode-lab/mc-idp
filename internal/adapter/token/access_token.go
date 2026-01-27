package token

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	tokenport "github.com/mandacode-com/mandacode-idp/internal/port/token"
)

type accessTokenClaims struct {
	PoolID   string   `json:"pid"`
	ClientID string   `json:"cid"`
	Roles    []string `json:"rol"`
	jwt.RegisteredClaims
}

// AccessTokenIssuer implements tokenport.AccessTokenIssuer.
type AccessTokenIssuer struct{}

func NewAccessTokenIssuer() *AccessTokenIssuer {
	return &AccessTokenIssuer{}
}

func (a *AccessTokenIssuer) Issue(
	claims tokenport.AccessTokenClaims,
	policy *tokenpolicy.TokenPolicy,
	key tokenport.ResolvedSigningKey,
) (string, error) {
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

var _ tokenport.AccessTokenIssuer = (*AccessTokenIssuer)(nil)

// AccessTokenVerifier implements tokenport.AccessTokenVerifier.
type AccessTokenVerifier struct{}

func NewAccessTokenVerifier() *AccessTokenVerifier {
	return &AccessTokenVerifier{}
}

func (a *AccessTokenVerifier) Verify(
	tokenStr string,
	key tokenport.VerificationKey,
) (*tokenport.AccessTokenClaims, error) {
	publicKey, err := parsePublicKey(key.Key, key.Algorithm)
	if err != nil {
		return nil, err
	}

	claims := &accessTokenClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
		return publicKey, nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	return convertAccessTokenClaims(claims)
}

var _ tokenport.AccessTokenVerifier = (*AccessTokenVerifier)(nil)

func convertAccessTokenClaims(claims *accessTokenClaims) (*tokenport.AccessTokenClaims, error) {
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
