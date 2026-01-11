package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type OIDCProviderRepository interface {
	Create(ctx context.Context, o *oidc.OIDCProvider) error
	FindByProviderID(ctx context.Context, providerID provider.ProviderID) (*oidc.OIDCProvider, error)
	Update(ctx context.Context, o *oidc.OIDCProvider) error
	Delete(ctx context.Context, providerID provider.ProviderID) error
}
