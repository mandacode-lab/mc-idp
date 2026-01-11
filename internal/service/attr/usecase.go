package attr

import "context"

type UseCase interface {
	CreateAttribute(ctx context.Context, input CreateAttributeInput) (*CreateAttributeResult, error)
	GetAttribute(ctx context.Context, input GetAttributeInput) (*GetAttributeResult, error)
	UpdateAttribute(ctx context.Context, input UpdateAttributeInput) (*UpdateAttributeResult, error)
	DeleteAttribute(ctx context.Context, input DeleteAttributeInput) (*DeleteAttributeResult, error)
	ListAttributes(ctx context.Context, input ListAttributesInput) (*ListAttributesResult, error)
	ListSystemAttributes(ctx context.Context, input ListSystemAttributesInput) (*ListSystemAttributesResult, error)
}
