package token

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type RefreshTokenSession struct {
	UserID     user.UserID
	Subject    user.Subject
	ClientID   client.ClientID
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
	IssuedAt   time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

type IssueRefreshTokenInput struct {
	UserID     user.UserID
	Subject    user.Subject
	ClientID   client.ClientID
	PoolID     pool.PoolID
	ProviderID provider.ProviderID
}

type RefreshTokenService interface {
	Issue(input IssueRefreshTokenInput) (string, error)
	Verify(poolID pool.PoolID, token string) (*RefreshTokenSession, error)
}
