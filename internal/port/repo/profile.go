package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type ProfileRepositoryListFilter struct {
	NicknameContains *string
	EmailContains    *string
	UserID           *user.UserInternalID
}

type ProfileRepository interface {
	Create(ctx context.Context, p *profile.Profile) (*profile.Profile, error)
	CreateTx(ctx context.Context, tx Tx, p *profile.Profile) (*profile.Profile, error)
	Update(ctx context.Context, p *profile.Profile) error
	UpdateTx(ctx context.Context, tx Tx, p *profile.Profile) error
	Delete(ctx context.Context, id profile.ProfileInternalID) error
	DeleteTx(ctx context.Context, tx Tx, id profile.ProfileInternalID) error
	List(ctx context.Context, opts ListOptions, filter *ProfileRepositoryListFilter) ([]*profile.Profile, error)
	FindByID(ctx context.Context, id profile.ProfileInternalID) (*profile.Profile, error)
	FindByUserID(ctx context.Context, userID user.UserInternalID) (*profile.Profile, error)
}
