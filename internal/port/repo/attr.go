package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type AttributeRepository interface {
	Create(ctx context.Context, a *attr.Attribute) error
	CreateWithTx(ctx context.Context, tx Tx, a *attr.Attribute) error
	FindByID(ctx context.Context, id attr.AttributeID) (*attr.Attribute, error)
	Update(ctx context.Context, a *attr.Attribute) error
	UpdateWithTx(ctx context.Context, tx Tx, a *attr.Attribute) error
	Delete(ctx context.Context, id attr.AttributeID) error
	DeleteWithTx(ctx context.Context, tx Tx, id attr.AttributeID) error
	List(ctx context.Context) ([]*attr.Attribute, error)
	FindByName(ctx context.Context, name attr.AttributeName) (*attr.Attribute, error)
	FindByDataType(ctx context.Context, dataType attr.AttributeDataType) ([]*attr.Attribute, error)
	FindSystemAttributes(ctx context.Context) ([]*attr.Attribute, error)
}
