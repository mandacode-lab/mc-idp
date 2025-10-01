package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserQueryRepository struct {
	client *ent.Client
}

func NewEntUserQueryRepository(client *ent.Client) out.UserQueryRepository {
	return &EntUserQueryRepository{client: client}
}

// Count implements out.UserQueryRepository.
func (r *EntUserQueryRepository) Count(ctx context.Context) (int, error) {
	return r.client.User.Query().Count(ctx)
}

func (r *EntUserQueryRepository) FindByID(ctx context.Context, id vo.UserID) (*entity.User, error) {
	entUser, err := r.client.User.Get(ctx, id.Value())
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUser), nil
}

func (r *EntUserQueryRepository) FindByPublicID(ctx context.Context, publicID vo.UserPublicID) (*entity.User, error) {
	entUser, err := r.client.User.Query().
		Where(entuser.PublicID(publicID.Value())).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUser), nil
}

func (r *EntUserQueryRepository) FindByIdentity(ctx context.Context, serviceID string, provider vo.Provider, providerID string) (*entity.User, error) {
	entUser, err := r.client.User.Query().
		Where(
			entuser.ServiceID(serviceID),
			entuser.ProviderEQ(provider),
			entuser.ProviderID(providerID),
		).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUser), nil
}

func (r *EntUserQueryRepository) List(ctx context.Context, filter *out.UserListFilter, options *out.UserListOptions) ([]*entity.User, int, error) {
	query := r.client.User.Query()

	// Apply filters
	if filter.ServiceID != nil {
		query = query.Where(entuser.ServiceID(*filter.ServiceID))
	}
	if filter.Provider != nil {
		query = query.Where(entuser.ProviderEQ(*filter.Provider))
	}
	if filter.ProviderID != nil {
		query = query.Where(entuser.ProviderID(*filter.ProviderID))
	}

	// Apply ordering
	switch options.Order {
	case out.UserListOrderCreatedAtAsc:
		query = query.Order(entuser.ByCreatedAt(sql.OrderAsc()))
	case out.UserListOrderCreatedAtDesc:
		query = query.Order(entuser.ByCreatedAt(sql.OrderDesc()))
	default:
		query = query.Order(entuser.ByCreatedAt(sql.OrderDesc()))
	}

	// Get total count
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and get results
	entUsers, err := query.
		Offset(options.Offset).
		Limit(options.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Convert to domain objects
	users := make([]*entity.User, len(entUsers))
	for i, entUser := range entUsers {
		users[i] = r.toDomain(entUser)
	}

	return users, total, nil
}

func (r *EntUserQueryRepository) toDomain(entUser *ent.User) *entity.User {
	return entity.NewUser(
		vo.NewUserID(entUser.ID),
		entUser.ServiceID,
		vo.NewUserPublicID(entUser.PublicID),
		entUser.ProviderID,
		entUser.Provider,
		entUser.CreatedAt,
		entUser.UpdatedAt,
	)
}
