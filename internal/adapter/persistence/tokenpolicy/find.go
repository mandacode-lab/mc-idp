package tokenpolicy

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	enttp "github.com/mandacode-com/mandacode-idp/ent/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	domainpolicy "github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByID finds a token policy by ID.
func (r *Repository) FindByID(ctx context.Context, id domainpolicy.TokenPolicyID) (*domainpolicy.TokenPolicy, error) {
	e, err := r.client.TokenPolicy.Query().
		Where(enttp.ID(id.String())).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}

// FindByPoolID finds token policies by pool ID with pagination and filtering.
func (r *Repository) FindByPoolID(
	ctx context.Context,
	poolID pool.PoolID,
	opts repo.ListOptions,
	filter *repo.TokenPolicyRepositoryListFilter,
) ([]*domainpolicy.TokenPolicy, error) {
	query := r.client.TokenPolicy.Query().
		Where(enttp.PoolID(poolID.String()))

	// Apply filters
	if filter != nil {
		if filter.TokenType != nil {
			query = query.Where(enttp.TokenTypeEQ(*filter.TokenType))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by created_at desc
	query = query.Order(ent.Desc(enttp.FieldCreatedAt))

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}

// FindViewByID finds a token policy with its signing key by ID.
func (r *Repository) FindViewByID(ctx context.Context, id domainpolicy.TokenPolicyID) (*repo.TokenPolicySigningKeyView, error) {
	e, err := r.client.TokenPolicy.Query().
		Where(enttp.ID(id.String())).
		WithCurrentSigningKey().
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	view := &repo.TokenPolicySigningKeyView{
		TokenPolicy: *toDomain(e),
	}

	if e.Edges.CurrentSigningKey != nil {
		// TODO: convert signing key - need signingkey adapter
		view.CurrentSigningKey = nil
	}

	return view, nil
}

// FindViewByPoolID finds token policies with their signing keys by pool ID.
func (r *Repository) FindViewByPoolID(
	ctx context.Context,
	poolID pool.PoolID,
	opts repo.ListOptions,
	filter *repo.TokenPolicyRepositoryListFilter,
) ([]*repo.TokenPolicySigningKeyView, error) {
	query := r.client.TokenPolicy.Query().
		Where(enttp.PoolID(poolID.String())).
		WithCurrentSigningKey()

	// Apply filters
	if filter != nil {
		if filter.TokenType != nil {
			query = query.Where(enttp.TokenTypeEQ(*filter.TokenType))
		}
	}

	// Apply pagination
	if opts.Limit > 0 {
		query = query.Limit(opts.Limit)
	}
	if opts.Offset > 0 {
		query = query.Offset(opts.Offset)
	}

	// Order by created_at desc
	query = query.Order(ent.Desc(enttp.FieldCreatedAt))

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]*repo.TokenPolicySigningKeyView, len(entities))
	for i, e := range entities {
		views[i] = &repo.TokenPolicySigningKeyView{
			TokenPolicy: *toDomain(e),
		}

		if e.Edges.CurrentSigningKey != nil {
			// TODO: convert signing key
			views[i].CurrentSigningKey = nil
		}
	}

	return views, nil
}
