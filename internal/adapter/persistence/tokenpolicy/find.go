package tokenpolicy

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	enttp "github.com/mandacode-com/mandacode-idp/ent/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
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
		view.CurrentSigningKey = toDomainSigningKey(e.Edges.CurrentSigningKey)
	}

	return view, nil
}

// FindViewByPoolIDAndType implements [repo.TokenPolicyRepository].
func (r *Repository) FindViewByPoolIDAndType(ctx context.Context, poolID pool.PoolID, tokenType tokenpolicy.TokenType) (*repo.TokenPolicySigningKeyView, error) {
	e, err := r.client.TokenPolicy.Query().
		Where(
			enttp.PoolID(poolID.String()),
			enttp.TokenTypeEQ(tokenType),
		).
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
		view.CurrentSigningKey = toDomainSigningKey(e.Edges.CurrentSigningKey)
	}
	return view, nil
}

// FindViewsByPoolID implements [repo.TokenPolicyRepository].
func (r *Repository) FindViewsByPoolID(ctx context.Context, poolID pool.PoolID) (map[tokenpolicy.TokenType]*repo.TokenPolicySigningKeyView, error) {
	entities, err := r.client.TokenPolicy.Query().
		Where(enttp.PoolID(poolID.String())).
		WithCurrentSigningKey().
		All(ctx)

	if err != nil {
		return nil, err
	}

	result := make(map[tokenpolicy.TokenType]*repo.TokenPolicySigningKeyView)
	for _, e := range entities {
		view := &repo.TokenPolicySigningKeyView{
			TokenPolicy: *toDomain(e),
		}
		if e.Edges.CurrentSigningKey != nil {
			view.CurrentSigningKey = toDomainSigningKey(e.Edges.CurrentSigningKey)
		}
		result[e.TokenType] = view
	}

	return result, nil
}
