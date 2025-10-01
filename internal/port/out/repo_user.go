package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserListFilter struct {
	ServiceID  *string
	Provider   *vo.Provider
	ProviderID *string
}

type UserListOrder string

const (
	UserListOrderCreatedAtAsc  UserListOrder = "created_at_asc"
	UserListOrderCreatedAtDesc UserListOrder = "created_at_desc"
)

type UserListOptions struct {
	Limit  int
	Offset int
	Order  UserListOrder
}

type UserRepository interface {
	Create(ctx context.Context, tx Tx, u *entity.User) (*entity.User, error)
	Update(ctx context.Context, tx Tx, u *entity.User) error
	Delete(ctx context.Context, tx Tx, u *entity.User) error
}

type UserQueryRepository interface {
	Count(ctx context.Context) (int, error)
	FindByID(ctx context.Context, id vo.UserID) (*entity.User, error)
	FindByPublicID(ctx context.Context, publicID vo.UserPublicID) (*entity.User, error)
	FindByIdentity(ctx context.Context, serviceID string, provider vo.Provider, providerID string) (*entity.User, error)
	List(ctx context.Context, filter *UserListFilter, options *UserListOptions) ([]*entity.User, int, error)
}
