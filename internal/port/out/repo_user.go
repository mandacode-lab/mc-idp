package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type UserListFilter struct {
	ServiceID  *userval.ServiceID
	ProviderID *string
	Provider   *shared.Provider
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
	Create(ctx context.Context, tx Tx, u *user.User) (*user.User, error)
	Update(ctx context.Context, tx Tx, u *user.User) error
	FindByID(ctx context.Context, id userval.ID) (*user.User, error)
	Delete(ctx context.Context, tx Tx, u *user.User) error
}

type UserQueryRepository interface {
	FindByID(ctx context.Context, id userval.ID) (*user.User, error)
	FindByPublicID(ctx context.Context, publicID userval.PublicID) (*user.User, error)
	FindByProviderID(ctx context.Context, serviceID userval.ServiceID, providerID string) (*user.User, error)
	FindByServiceID(ctx context.Context, serviceID userval.ServiceID) ([]*user.User, error)
	List(ctx context.Context, filter *UserListFilter, options *UserListOptions) ([]*user.User, int, error)
}
