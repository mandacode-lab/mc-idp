package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreatePoolCmd struct {
	Name        string
	Description string
}

type CreatePoolResult struct {
	PoolID string
}

type GetPoolCmd struct {
	PoolID string
}

type GetPoolResult struct {
	Pool *pool.Pool
}

type UpdatePoolCmd struct {
	PoolID      string
	Name        *string
	Description *string
}

type UpdatePoolResult struct {
	Pool *pool.Pool
}

type DeletePoolCmd struct {
	PoolID string
}

type DeletePoolResult struct {
	Success bool
}

type ListPoolsCmd struct{}

type ListPoolsResult struct {
	Pools []*pool.Pool
}

type AddAttributeToPoolCmd struct {
	PoolID      string
	AttributeID string
	Required    bool
	Mutable     bool
}

type AddAttributeToPoolResult struct {
	Success bool
}

type RemoveAttributeFromPoolCmd struct {
	PoolID      string
	AttributeID string
}

type RemoveAttributeFromPoolResult struct {
	Success bool
}

type UpdatePoolAttributeCmd struct {
	PoolID      string
	AttributeID string
	Required    *bool
	Mutable     *bool
}

type UpdatePoolAttributeResult struct {
	PoolAttribute *pool.PoolAttribute
}

type GetPoolAttributesCmd struct {
	PoolID string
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
