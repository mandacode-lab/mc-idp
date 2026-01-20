package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolRepositoryListFilter struct {
	NameContains *string
}

type PoolRepository interface {
	Create(ctx context.Context, p *pool.Pool) error
	CreateWithTx(ctx context.Context, tx Tx, p *pool.Pool) error
	FindByID(ctx context.Context, id pool.PoolID) (*pool.Pool, error)
	Update(ctx context.Context, p *pool.Pool) error
	UpdateWithTx(ctx context.Context, tx Tx, p *pool.Pool) error
	Delete(ctx context.Context, id pool.PoolID) error
	DeleteWithTx(ctx context.Context, tx Tx, id pool.PoolID) error
	List(ctx context.Context, opts ListOptions, filter *PoolRepositoryListFilter) ([]*pool.Pool, error)
}
