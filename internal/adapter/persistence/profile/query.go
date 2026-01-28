package profile

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entprofile "github.com/mandacode-com/mandacode-idp/ent/profile"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// FindByID implements [repo.ProfileRepository].
func (r *ProfileRepository) FindByID(ctx context.Context, id profile.ProfileInternalID) (*profile.Profile, error) {
	p, err := r.client.Profile.Query().
		Where(entprofile.IDEQ(id.Int64())).
		WithUser().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p), nil
}

// FindByUserID implements [repo.ProfileRepository].
func (r *ProfileRepository) FindByUserID(ctx context.Context, userID user.UserInternalID) (*profile.Profile, error) {
	p, err := r.client.Profile.Query().
		Where(entprofile.HasUserWith(entuser.IDEQ(userID.Int64()))).
		WithUser().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(p), nil
}

// List implements [repo.ProfileRepository].
func (r *ProfileRepository) List(ctx context.Context, opts repo.ListOptions, filter *repo.ProfileRepositoryListFilter) ([]*profile.Profile, error) {
	query := r.client.Profile.Query().
		WithUser()

	// Apply filters
	if filter != nil {
		if filter.NicknameContains != nil {
			query = query.Where(entprofile.NicknameContains(*filter.NicknameContains))
		}
		if filter.EmailContains != nil {
			query = query.Where(entprofile.EmailContains(*filter.EmailContains))
		}
		if filter.UserID != nil {
			query = query.Where(entprofile.HasUserWith(entuser.IDEQ(filter.UserID.Int64())))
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
	query = query.Order(ent.Asc(entprofile.FieldCreatedAt))

	profiles, err := query.All(ctx)
	if err != nil {
		return nil, err
	}

	return toDomainList(profiles), nil
}
