package token

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type AccessTokenClaims struct {
	Subject  user.Subject
	Audience []domain.Audience
	ClientID client.ClientID
	PoolID   pool.PoolID
	Roles    []user.Role
}

type AccessTokenService interface {
	Issue(poolID pool.PoolID, claims AccessTokenClaims) (string, error)
	Verify(poolID pool.PoolID, token string) (*AccessTokenClaims, error)
}
