package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserRepositoryListFilter struct {
	SubjectContains *string
	PoolID          *pool.PoolID
}

type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	CreateWithTx(ctx context.Context, tx Tx, u *user.User) error
	FindByID(ctx context.Context, id user.UserID) (*user.User, error)
	FindBySubject(ctx context.Context, subject user.Subject) (*user.User, error)
	Update(ctx context.Context, u *user.User) error
	UpdateWithTx(ctx context.Context, tx Tx, u *user.User) error
	Delete(ctx context.Context, id user.UserID) error
	DeleteWithTx(ctx context.Context, tx Tx, id user.UserID) error
	List(ctx context.Context, opts ListOptions, filter *UserRepositoryListFilter) ([]*user.User, error)
}
