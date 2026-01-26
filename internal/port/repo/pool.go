package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolRepositoryListFilter struct {
	NameContains *string
}

type PoolRepository interface {
	Create(ctx context.Context, p *pool.Pool) (*pool.Pool, error)
	CreateTx(ctx context.Context, tx Tx, p *pool.Pool) (*pool.Pool, error)
	Update(ctx context.Context, p *pool.Pool) error
	UpdateTx(ctx context.Context, tx Tx, p *pool.Pool) error
	Delete(ctx context.Context, poolID pool.PoolID) error
	DeleteTx(ctx context.Context, tx Tx, poolID pool.PoolID) error
	List(ctx context.Context, opts ListOptions, filter *PoolRepositoryListFilter) ([]*pool.Pool, error)
	FindByID(ctx context.Context, id pool.PoolInternalID) (*pool.Pool, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID) (*pool.Pool, error)
}
