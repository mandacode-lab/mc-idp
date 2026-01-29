package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserRepositoryListFilter struct {
	SubjectContains *string
	PoolID          *pool.PoolID
}

type FullUser struct {
	User *user.User
	Pool *pool.Pool
}

type UserRepository interface {
	Create(ctx context.Context, u *user.User) (*user.User, error)
	CreateTx(ctx context.Context, tx Tx, u *user.User) (*user.User, error)
	Update(ctx context.Context, u *user.User) error
	UpdateTx(ctx context.Context, tx Tx, u *user.User) error
	Delete(ctx context.Context, subject user.Subject) error
	DeleteTx(ctx context.Context, tx Tx, subject user.Subject) error
	List(ctx context.Context, opts ListOptions, filter *UserRepositoryListFilter) ([]*user.User, error)
	FindByID(ctx context.Context, id user.UserInternalID) (*user.User, error)
	FindBySubject(ctx context.Context, subject user.Subject) (*user.User, error)
	FindFullByID(ctx context.Context, id user.UserInternalID) (*FullUser, error)
	FindFullBySubject(ctx context.Context, subject user.Subject) (*FullUser, error)
	FindByProviderAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID user.ProviderUID) (*user.User, error)
	FindFullByProviderAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID user.ProviderUID) (*FullUser, error)
}
