package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserProviderRepository interface {
	Create(ctx context.Context, u *user.UserProvider) error
	FindByUserID(ctx context.Context, userID user.UserID) ([]*user.UserProvider, error)
	FindByProviderIDAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID user.ProviderUID) (*user.UserProvider, error)
	Delete(ctx context.Context, userID user.UserID, providerID provider.ProviderID) error
	DeleteByUserID(ctx context.Context, userID user.UserID) error
}
