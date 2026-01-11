package pool

import "context"

type UseCase interface {
	CreatePool(ctx context.Context, input CreatePoolInput) (*CreatePoolResult, error)
	GetPool(ctx context.Context, input GetPoolInput) (*GetPoolResult, error)
	UpdatePool(ctx context.Context, input UpdatePoolInput) (*UpdatePoolResult, error)
	DeletePool(ctx context.Context, input DeletePoolInput) (*DeletePoolResult, error)
	ListPools(ctx context.Context, input ListPoolsInput) (*ListPoolsResult, error)
	AddAttributeToPool(ctx context.Context, input AddAttributeToPoolInput) (*AddAttributeToPoolResult, error)
	RemoveAttributeFromPool(ctx context.Context, input RemoveAttributeFromPoolInput) (*RemoveAttributeFromPoolResult, error)
	UpdatePoolAttribute(ctx context.Context, input UpdatePoolAttributeInput) (*UpdatePoolAttributeResult, error)
	GetPoolAttributes(ctx context.Context, input GetPoolAttributesInput) (*GetPoolAttributesResult, error)
}
