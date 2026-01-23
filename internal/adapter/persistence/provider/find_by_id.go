package provider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// FindByID finds a provider by ID.
func (r *Repository) FindByID(ctx context.Context, id provider.ProviderID) (*provider.Provider, error) {
	e, err := r.client.Provider.Query().
		Where(entprovider.ID(id.String())).
		WithOidc().
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
