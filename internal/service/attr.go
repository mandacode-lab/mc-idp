package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type CreateAttributeCmd struct {
	Name     string
	DataType string
	System   bool
}

type CreateAttributeResult struct {
	AttributeID string
}

type GetAttributeCmd struct {
	AttributeID string
}

type GetAttributeResult struct {
	Attribute *attr.Attribute
}

type UpdateAttributeCmd struct {
	AttributeID string
	Name        *string
	DataType    *string
	System      *bool
}

type UpdateAttributeResult struct {
	Attribute *attr.Attribute
}

type DeleteAttributeCmd struct {
	AttributeID string
}

type DeleteAttributeResult struct {
	Success bool
}

type ListAttributesCmd struct{}

type ListAttributesResult struct {
	Attributes []*attr.Attribute
}

type ListSystemAttributesCmd struct{}

type ListSystemAttributesResult struct {
	Attributes []*attr.Attribute
}

type AttributeService interface {
	CreateAttribute(ctx context.Context, input CreateAttributeCmd) (*CreateAttributeResult, error)
	GetAttribute(ctx context.Context, input GetAttributeCmd) (*GetAttributeResult, error)
	UpdateAttribute(ctx context.Context, input UpdateAttributeCmd) (*UpdateAttributeResult, error)
	DeleteAttribute(ctx context.Context, input DeleteAttributeCmd) (*DeleteAttributeResult, error)
	ListAttributes(ctx context.Context, input ListAttributesCmd) (*ListAttributesResult, error)
	ListSystemAttributes(ctx context.Context, input ListSystemAttributesCmd) (*ListSystemAttributesResult, error)
}
