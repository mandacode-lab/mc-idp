package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ProviderAttributeMappingRepository interface {
	Create(ctx context.Context, pam *provider.ProviderAttributeMapping) error
	FindByProviderID(ctx context.Context, providerID provider.ProviderID) ([]*provider.ProviderAttributeMapping, error)
	FindByProviderIDAndAttributeID(ctx context.Context, providerID provider.ProviderID, attrID attr.AttributeID) (*provider.ProviderAttributeMapping, error)
	Update(ctx context.Context, pam *provider.ProviderAttributeMapping) error
	Delete(ctx context.Context, providerID provider.ProviderID, attrID attr.AttributeID) error
	DeleteByProviderID(ctx context.Context, providerID provider.ProviderID) error
}
