package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

type TokenPolicyRepositoryListFilter struct {
	PoolID    *pool.PoolID
	TokenType *tokenpolicy.TokenType
}

type FullTokenPolicy struct {
	TokenPolicy       *tokenpolicy.TokenPolicy
	CurrentSigningKey *signingkey.SigningKey
}

type TokenPolicyRepository interface {
	Create(ctx context.Context, tp *tokenpolicy.TokenPolicy) (*tokenpolicy.TokenPolicy, error)
	CreateTx(ctx context.Context, tx Tx, tp *tokenpolicy.TokenPolicy) (*tokenpolicy.TokenPolicy, error)
	Update(ctx context.Context, tp *tokenpolicy.TokenPolicy) error
	UpdateTx(ctx context.Context, tx Tx, tp *tokenpolicy.TokenPolicy) error
	Delete(ctx context.Context, id tokenpolicy.TokenPolicyID) error
	DeleteTx(ctx context.Context, tx Tx, id tokenpolicy.TokenPolicyID) error
	DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error
	FindByID(ctx context.Context, id tokenpolicy.TokenPolicyID) (*tokenpolicy.TokenPolicy, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID, opts ListOptions, filter *TokenPolicyRepositoryListFilter) ([]*tokenpolicy.TokenPolicy, error)
	FindFullByID(ctx context.Context, id tokenpolicy.TokenPolicyID) (*FullTokenPolicy, error)
	FindFullByPoolID(ctx context.Context, poolID pool.PoolID) (map[tokenpolicy.TokenType]*FullTokenPolicy, error)
	FindFullByPoolIDAndType(ctx context.Context, poolID pool.PoolID, tokenType tokenpolicy.TokenType) (*FullTokenPolicy, error)
}
