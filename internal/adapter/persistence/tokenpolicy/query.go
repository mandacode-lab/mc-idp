package tokenpolicy

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entpool "github.com/mandacode-com/mandacode-idp/ent/pool"
	enttp "github.com/mandacode-com/mandacode-idp/ent/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindByID(ctx context.Context, id tokenpolicy.TokenPolicyID) (*tokenpolicy.TokenPolicy, error) {
	tp, err := r.client.TokenPolicy.Query().
		Where(enttp.PolicyIDEQ(id.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(tp), nil
}

// FindByPoolID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindByPoolID(ctx context.Context, poolID pool.PoolID, opts repo.ListOptions, filter *repo.TokenPolicyRepositoryListFilter) ([]*tokenpolicy.TokenPolicy, error) {
	query := r.client.TokenPolicy.Query().
		Where(enttp.HasPoolWith(entpool.PoolIDEQ(poolID.String())))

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

	// Order by
	query = query.Order(ent.Asc(enttp.FieldCreatedAt))

	policies, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(policies), nil
}

// FindFullByID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindFullByID(ctx context.Context, id tokenpolicy.TokenPolicyID) (*repo.FullTokenPolicy, error) {
	tp, err := r.client.TokenPolicy.Query().
		Where(enttp.PolicyIDEQ(id.String())).
		WithCurrentSigningKey().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toFullDomain(tp), nil
}

// FindFullByPoolID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindFullByPoolID(ctx context.Context, poolID pool.PoolID) (map[tokenpolicy.TokenType]*repo.FullTokenPolicy, error) {
	policies, err := r.client.TokenPolicy.Query().
		Where(enttp.HasPoolWith(entpool.PoolIDEQ(poolID.String()))).
		WithCurrentSigningKey().
		All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[tokenpolicy.TokenType]*repo.FullTokenPolicy)
	for _, tp := range policies {
		full := toFullDomain(tp)
		result[tp.TokenType] = full
	}

	return result, nil
}

// FindFullByPoolIDAndType implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindFullByPoolIDAndType(ctx context.Context, poolID pool.PoolID, tokenType tokenpolicy.TokenType) (*repo.FullTokenPolicy, error) {
	tp, err := r.client.TokenPolicy.Query().
		Where(
			enttp.HasPoolWith(entpool.PoolIDEQ(poolID.String())),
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

	full := toFullDomain(tp)
	return full, nil
}
