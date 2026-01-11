package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type PoolAttributeRepository interface {
	Create(ctx context.Context, pa *pool.PoolAttribute) error
	FindByPoolID(ctx context.Context, poolID pool.PoolID) ([]*pool.PoolAttribute, error)
	FindByPoolIDAndAttributeID(ctx context.Context, poolID pool.PoolID, attrID attr.AttributeID) (*pool.PoolAttribute, error)
	Update(ctx context.Context, pa *pool.PoolAttribute) error
	Delete(ctx context.Context, poolID pool.PoolID, attrID attr.AttributeID) error
	DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error
	FindRequiredByPoolID(ctx context.Context, poolID pool.PoolID) ([]*pool.PoolAttribute, error)
}
