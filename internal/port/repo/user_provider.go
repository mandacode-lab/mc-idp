package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

type UserProviderRepositoryListFilter struct {
	ProviderID *provider.ProviderID
}

type UserProviderRepository interface {
	Create(ctx context.Context, u *userprovider.UserProvider) error
	CreateWithTx(ctx context.Context, tx Tx, u *userprovider.UserProvider) error
	FindByUserID(ctx context.Context, userID user.UserID, opts ListOptions, filter *UserProviderRepositoryListFilter) ([]*userprovider.UserProvider, error)
	FindByProviderIDAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID userprovider.ProviderUID) (*userprovider.UserProvider, error)
	Delete(ctx context.Context, userID user.UserID, providerID provider.ProviderID) error
	DeleteWithTx(ctx context.Context, tx Tx, userID user.UserID, providerID provider.ProviderID) error
	DeleteByUserID(ctx context.Context, userID user.UserID) error
	DeleteByUserIDWithTx(ctx context.Context, tx Tx, userID user.UserID) error
}
