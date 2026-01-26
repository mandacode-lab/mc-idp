package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserRepositoryListFilter struct {
	SubjectContains *string
	PoolID          *pool.PoolInternalID
}

type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	CreateTx(ctx context.Context, tx Tx, u *user.User) error
	FindByID(ctx context.Context, id user.UserInternalID) (*user.User, error)
	FindBySubject(ctx context.Context, subject user.Subject) (*user.User, error)
	Update(ctx context.Context, u *user.User) error
	UpdateTx(ctx context.Context, tx Tx, u *user.User) error
	Delete(ctx context.Context, id user.UserInternalID) error
	DeleteTx(ctx context.Context, tx Tx, id user.UserInternalID) error
	DeleteBySubject(ctx context.Context, subject user.Subject) error
	DeleteBySubjectTx(ctx context.Context, tx Tx, subject user.Subject) error
	List(ctx context.Context, opts ListOptions, filter *UserRepositoryListFilter) ([]*user.User, error)
}
