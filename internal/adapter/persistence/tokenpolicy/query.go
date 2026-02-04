package tokenpolicy

import (
	"context"

	"github.com/mandacode-lab/mc-idp/ent"
	entpool "github.com/mandacode-lab/mc-idp/ent/pool"
	enttp "github.com/mandacode-lab/mc-idp/ent/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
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

	return toDomain(tp)
}

// FindByPoolID implements [repo.TokenPolicyRepository].
func (r *tokenPolicyRepository) FindByPoolID(ctx context.Context, poolID pool.PoolID, opts repo.ListOptions, filter *repo.TokenPolicyRepositoryListFilter) ([]*tokenpolicy.TokenPolicy, error) {
	query := r.client.TokenPolicy.Query()

	// Apply filters
	if filter != nil {
		if filter.PoolID != nil {
			query = query.Where(enttp.HasPoolWith(entpool.PoolIDEQ(filter.PoolID.String())))
		} else if poolID.String() != "" {
			query = query.Where(enttp.HasPoolWith(entpool.PoolIDEQ(poolID.String())))
		}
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

	return toDomainList(policies)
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

	return toFullDomain(tp)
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
		full, err := toFullDomain(tp)
		if err != nil {
			return nil, err
		}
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

	full, err := toFullDomain(tp)
	if err != nil {
		return nil, err
	}
	return full, nil
}
