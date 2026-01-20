package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreatePoolCmd struct {
	Name        pool.PoolName
	Description pool.PoolDescription
}

type CreatePoolResult struct {
	PoolID pool.PoolID
}

type GetPoolCmd struct {
	PoolID pool.PoolID
}

type GetPoolResult struct {
	Pool *pool.Pool
}

type UpdatePoolCmd struct {
	PoolID      pool.PoolID
	Name        *pool.PoolName
	Description *pool.PoolDescription
}

type UpdatePoolResult struct {
	Pool *pool.Pool
}

type DeletePoolCmd struct {
	PoolID pool.PoolID
}

type DeletePoolResult struct {
	Success bool
}

type ListPoolsCmd struct{}

type ListPoolsResult struct {
	Pools []*pool.Pool
}

type AddAttributeToPoolCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
	Required    bool
	Mutable     bool
}

type AddAttributeToPoolResult struct {
	Success bool
}

type RemoveAttributeFromPoolCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
}

type RemoveAttributeFromPoolResult struct {
	Success bool
}

type UpdatePoolAttributeCmd struct {
	PoolID      pool.PoolID
	AttributeID attr.AttributeID
	Required    *bool
	Mutable     *bool
}

type UpdatePoolAttributeResult struct {
	PoolAttribute *pool.PoolAttribute
}

type GetPoolAttributesCmd struct {
	PoolID pool.PoolID
}

type GetPoolAttributesResult struct {
	PoolAttributes []*pool.PoolAttribute
}

type PoolService interface {
	CreatePool(ctx context.Context, input CreatePoolCmd) (*CreatePoolResult, error)
	GetPool(ctx context.Context, input GetPoolCmd) (*GetPoolResult, error)
	UpdatePool(ctx context.Context, input UpdatePoolCmd) (*UpdatePoolResult, error)
	DeletePool(ctx context.Context, input DeletePoolCmd) (*DeletePoolResult, error)
	ListPools(ctx context.Context, input ListPoolsCmd) (*ListPoolsResult, error)
	AddAttributeToPool(ctx context.Context, input AddAttributeToPoolCmd) (*AddAttributeToPoolResult, error)
	RemoveAttributeFromPool(ctx context.Context, input RemoveAttributeFromPoolCmd) (*RemoveAttributeFromPoolResult, error)
	UpdatePoolAttribute(ctx context.Context, input UpdatePoolAttributeCmd) (*UpdatePoolAttributeResult, error)
	GetPoolAttributes(ctx context.Context, input GetPoolAttributesCmd) (*GetPoolAttributesResult, error)
}
