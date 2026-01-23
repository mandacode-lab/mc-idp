package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type AttributeRepositoryListFilter struct {
	System       *bool
	NameContains *string
	DataType     *attr.AttributeDataType
}

type AttributeRepository interface {
	Create(ctx context.Context, a *attr.Attribute) error
	CreateTx(ctx context.Context, tx Tx, a *attr.Attribute) error
	Update(ctx context.Context, a *attr.Attribute) error
	UpdateTx(ctx context.Context, tx Tx, a *attr.Attribute) error
	Delete(ctx context.Context, id attr.AttributeID) error
	DeleteTx(ctx context.Context, tx Tx, id attr.AttributeID) error
	List(ctx context.Context, opts ListOptions, filter *AttributeRepositoryListFilter) ([]*attr.Attribute, error)
	FindByID(ctx context.Context, id attr.AttributeID) (*attr.Attribute, error)
	FindByInternalID(ctx context.Context, internalID attr.AttributeInternalID) (*attr.Attribute, error)
}
