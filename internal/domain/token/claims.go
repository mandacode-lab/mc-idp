package token

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
	TokenTypePending TokenType = "pending"
	TokenTypeIDToken TokenType = "id"
)

// TokenIssuer
type TokenClaims interface {
	Type() TokenType
}

type AccessTokenClaims struct {
	PoolID   pool.PoolID
	Subject  user.Subject
	ClientID client.ClientID
	Issuer   pool.Issuer
	Audience []client.Audience
}

func (c AccessTokenClaims) Type() TokenType {
	return TokenTypeAccess
}

type RefreshTokenClaims struct {
	Subject user.Subject
}

func (c RefreshTokenClaims) Type() TokenType {
	return TokenTypeRefresh
}

type PendingTokenClaims struct {
	Subject user.Subject
}

func (c PendingTokenClaims) Type() TokenType {
	return TokenTypePending
}

type IDTokenClaims struct {
	PoolID   pool.PoolID
	Subject  user.Subject
	ClientID client.ClientID
	Issuer   pool.Issuer
	Audience []client.Audience
}

func (c IDTokenClaims) Type() TokenType {
	return TokenTypeIDToken
}
