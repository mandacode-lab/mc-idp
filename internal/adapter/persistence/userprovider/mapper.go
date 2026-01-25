package userprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
)

func toDomain(e *ent.UserProvider) *userprovider.UserProvider {
	if e == nil {
		return nil
	}

	return userprovider.NewUserProvider(
		user.UserInternalID(e.UserID),
		provider.ProviderInternalID(e.ProviderID),
		userprovider.ProviderUID(e.ProviderUID),
		e.CreatedAt,
	)
}

func toDomainList(entities []*ent.UserProvider) []*userprovider.UserProvider {
	result := make([]*userprovider.UserProvider, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
