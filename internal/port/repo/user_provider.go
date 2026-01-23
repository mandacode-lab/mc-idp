package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

type UserProviderRepositoryListFilter struct {
	ProviderID *provider.ProviderInternalID
}

type UserProviderRepository interface {
	Create(ctx context.Context, u *userprovider.UserProvider) error
	CreateTx(ctx context.Context, tx Tx, u *userprovider.UserProvider) error
	FindByUserID(ctx context.Context, userID user.UserInternalID, opts ListOptions, filter *UserProviderRepositoryListFilter) ([]*userprovider.UserProvider, error)
	FindByProviderIDAndProviderUID(ctx context.Context, providerID provider.ProviderInternalID, providerUID userprovider.ProviderUID) (*userprovider.UserProvider, error)
	Delete(ctx context.Context, userID user.UserInternalID, providerID provider.ProviderInternalID) error
	DeleteTx(ctx context.Context, tx Tx, userID user.UserInternalID, providerID provider.ProviderInternalID) error
	DeleteByUserID(ctx context.Context, userID user.UserInternalID) error
	DeleteByUserIDTx(ctx context.Context, tx Tx, userID user.UserInternalID) error
}
