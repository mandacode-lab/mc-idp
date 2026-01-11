package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserAttributeRepository interface {
	Create(ctx context.Context, ua *user.UserAttribute) error
	FindByUserID(ctx context.Context, userID user.UserID) ([]*user.UserAttribute, error)
	FindByUserIDAndAttributeID(ctx context.Context, userID user.UserID, attrID attr.AttributeID) (*user.UserAttribute, error)
	Update(ctx context.Context, ua *user.UserAttribute) error
	Delete(ctx context.Context, userID user.UserID, attrID attr.AttributeID) error
	DeleteByUserID(ctx context.Context, userID user.UserID) error
}
