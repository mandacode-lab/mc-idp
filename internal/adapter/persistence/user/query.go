package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	entprovider "github.com/mandacode-com/mandacode-idp/ent/provider"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	entuserprovider "github.com/mandacode-com/mandacode-idp/ent/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByID implements [repo.UserRepository].
func (r *UserRepository) FindByID(ctx context.Context, id user.UserInternalID) (*user.User, error) {
	u, err := r.client.User.Query().
		Where(entuser.IDEQ(id.Int64())).
		WithProviders().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(u), nil
}

// FindBySubject implements [repo.UserRepository].
func (r *UserRepository) FindBySubject(ctx context.Context, subject user.Subject) (*user.User, error) {
	u, err := r.client.User.Query().
		Where(entuser.SubjectEQ(subject.String())).
		WithProviders().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(u), nil
}

// FindByProviderAndProviderUID implements [repo.UserRepository].
func (r *UserRepository) FindByProviderAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID user.ProviderUID) (*user.User, error) {
	// First find the Provider to get its internal ID
	prov, err := r.client.Provider.Query().
		Where(entprovider.ProviderIDEQ(providerID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	// Find the UserProvider entry
	up, err := r.client.UserProvider.Query().
		Where(
			entuserprovider.ProviderIDEQ(prov.ID),
			entuserprovider.ProviderUID(providerUID.String()),
		).
		QueryUser().
		WithProviders().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(up), nil
}

// FindFullByID implements [repo.UserRepository].
func (r *UserRepository) FindFullByID(ctx context.Context, id user.UserInternalID) (*repo.FullUser, error) {
	u, err := r.client.User.Query().
		Where(entuser.IDEQ(id.Int64())).
		WithProviders().
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	domainUser := toDomain(u)
	domainPool := poolToDomain(u.Edges.Pool)

	return &repo.FullUser{
		User: domainUser,
		Pool: domainPool,
	}, nil
}

// FindFullBySubject implements [repo.UserRepository].
func (r *UserRepository) FindFullBySubject(ctx context.Context, subject user.Subject) (*repo.FullUser, error) {
	u, err := r.client.User.Query().
		Where(entuser.SubjectEQ(subject.String())).
		WithProviders().
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	domainUser := toDomain(u)
	domainPool := poolToDomain(u.Edges.Pool)

	return &repo.FullUser{
		User: domainUser,
		Pool: domainPool,
	}, nil
}

// FindFullByProviderAndProviderUID implements [repo.UserRepository].
func (r *UserRepository) FindFullByProviderAndProviderUID(ctx context.Context, providerID provider.ProviderID, providerUID user.ProviderUID) (*repo.FullUser, error) {
	// First find the Provider to get its internal ID
	prov, err := r.client.Provider.Query().
		Where(entprovider.ProviderIDEQ(providerID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	// Find the UserProvider entry
	u, err := r.client.UserProvider.Query().
		Where(
			entuserprovider.ProviderIDEQ(prov.ID),
			entuserprovider.ProviderUID(providerUID.String()),
		).
		QueryUser().
		WithProviders().
		WithPool().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	domainUser := toDomain(u)
	domainPool := poolToDomain(u.Edges.Pool)

	return &repo.FullUser{
		User: domainUser,
		Pool: domainPool,
	}, nil
}

// List implements [repo.UserRepository].
func (r *UserRepository) List(ctx context.Context, opts repo.ListOptions, filter *repo.UserRepositoryListFilter) ([]*user.User, error) {
	query := r.client.User.Query().
		WithProviders()

	// Apply filters
	if filter != nil {
		if filter.SubjectContains != nil {
			query = query.Where(entuser.SubjectContains(*filter.SubjectContains))
		}
		if filter.PoolID != nil {
			// Use join to filter by pool_id (string)
			query = query.Where(entuser.HasPoolWith(entpool.PoolIDEQ(filter.PoolID.String())))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by
	query = query.Order(ent.Desc(entuser.FieldCreatedAt))

	users, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(users), nil
}
