package userprovider

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entup "github.com/mandacode-com/mandacode-idp/ent/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

func (r *Repository) FindByUserID(
	ctx context.Context,
	userID user.UserInternalID,
	opts repo.ListOptions,
	filter *repo.UserProviderRepositoryListFilter,
) ([]*userprovider.UserProvider, error) {
	query := r.client.UserProvider.Query().
		Where(entup.UserID(userID.String()))

	if filter != nil {
		if filter.ProviderID != nil {
			query = query.Where(entup.ProviderID((*filter.ProviderID).String()))
		}
	}

	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	query = query.Order(ent.Desc(entup.FieldCreatedAt))

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}

func (r *Repository) FindByProviderIDAndProviderUID(
	ctx context.Context,
	providerID provider.ProviderInternalID,
	providerUID userprovider.ProviderUID,
) (*userprovider.UserProvider, error) {
	e, err := r.client.UserProvider.Query().
		Where(
			entup.ProviderID(providerID.String()),
			entup.ProviderUID(providerUID.String()),
		).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
