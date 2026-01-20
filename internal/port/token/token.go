package token

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type Claims interface {
	GetExpirationTime() (*time.Time, error)
	GetIssuedAt() (*time.Time, error)
	GetNotBefore() (*time.Time, error)
	GetIssuer() (string, error)
	GetSubject() (string, error)
	GetAudience() ([]string, error)
}

type TokenService interface {
	Issue(claims Claims) (string, error)
	Verify(poolID pool.PoolID, token string) (Claims, error)
}
