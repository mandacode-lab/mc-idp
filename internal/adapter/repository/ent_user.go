package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserRepository struct {
	client *ent.Client
}

func NewEntUserRepository(client *ent.Client) out.UserRepository {
	return &EntUserRepository{client: client}
}

func (r *EntUserRepository) Create(ctx context.Context, tx out.Tx, u *entity.User) (*entity.User, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.User.Create().
		SetPublicID(u.PublicID().Value()).
		SetServiceID(u.ServiceID()).
		SetProviderID(u.ProviderID()).
		SetProvider(u.Provider()).
		SetCreatedAt(u.CreatedAt()).
		SetUpdatedAt(u.UpdatedAt()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(created), nil
}

func (r *EntUserRepository) Update(ctx context.Context, tx out.Tx, u *entity.User) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.User.UpdateOneID(u.ID().Value()).
		SetProviderID(u.ProviderID()).
		SetUpdatedAt(u.UpdatedAt()).
		Exec(ctx)
}

func (r *EntUserRepository) Delete(ctx context.Context, tx out.Tx, u *entity.User) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.User.DeleteOneID(u.ID().Value()).Exec(ctx)
}

func (r *EntUserRepository) toDomain(entUser *ent.User) *entity.User {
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
