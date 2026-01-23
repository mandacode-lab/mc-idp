package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entsk "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Find finds a signing key by key ID.
func (r *Repository) Find(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error) {
	e, err := r.client.SigningKey.Query().
		Where(entsk.ID(keyID.String())).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}

// FindByPoolID finds signing keys by pool ID with pagination and filtering.
func (r *Repository) FindByPoolID(ctx context.Context, poolID pool.PoolID, opts repo.ListOptions, filter *repo.SigningKeyRepositoryListFilter) ([]*signingkey.SigningKey, error) {
	query := r.client.SigningKey.Query().
		Where(entsk.PoolID(poolID.String()))

	// Apply filters
	if filter != nil {
		if filter.Active != nil && *filter.Active {
			query = query.Where(entsk.StatusEQ(signingkey.KeyStatusActive))
		}
		if filter.KeyID != nil {
			query = query.Where(entsk.ID(filter.KeyID.String()))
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
	query = query.Order(entsk.ByCreatedAt())

	entities, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(entities), nil
}

// FindActiveByPoolID finds the active signing key for a pool.
func (r *Repository) FindActiveByPoolID(ctx context.Context, poolID pool.PoolID) (*signingkey.SigningKey, error) {
	e, err := r.client.SigningKey.Query().
		Where(
			entsk.PoolID(poolID.String()),
			entsk.StatusEQ(signingkey.KeyStatusActive),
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
