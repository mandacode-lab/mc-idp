package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserRepository interface {
	Create(ctx context.Context, u *user.User) error
	FindByID(ctx context.Context, id user.UserID) (*user.User, error)
	Update(ctx context.Context, u *user.User) error
	Delete(ctx context.Context, id user.UserID) error
	List(ctx context.Context) ([]*user.User, error)
}
