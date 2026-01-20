package service

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type CreateAttributeCmd struct {
	Name     attr.AttributeName
	DataType attr.AttributeDataType
	System   bool
}

type CreateAttributeResult struct {
	AttributeID attr.AttributeID
}

type GetAttributeCmd struct {
	AttributeID attr.AttributeID
}

type GetAttributeResult struct {
	Attribute *attr.Attribute
}

type UpdateAttributeCmd struct {
	AttributeID attr.AttributeID
	Name        *attr.AttributeName
	DataType    *attr.AttributeDataType
	System      *bool
}

type UpdateAttributeResult struct {
	Attribute *attr.Attribute
}

type DeleteAttributeCmd struct {
	AttributeID attr.AttributeID
}

type DeleteAttributeResult struct {
	Success bool
}

type ListAttributesCmd struct {
	NameContains *string
	DataType     *attr.AttributeDataType
	Limit        int
	Offset       int
}

type ListAttributesResult struct {
	Attributes []*attr.Attribute
}

type ListSystemAttributesCmd struct {
	NameContains *string
	DataType     *attr.AttributeDataType
	Limit        int
	Offset       int
}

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
