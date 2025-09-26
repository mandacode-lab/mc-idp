package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserRepository struct {
	client *ent.Client
}

func NewEntUserRepository(client *ent.Client) out.UserRepository {
	return &EntUserRepository{client: client}
}

func (r *EntUserRepository) Create(ctx context.Context, tx out.Tx, u *user.User) (*user.User, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.User.Create().
		SetPublicID(u.PublicID().Value()).
		SetServiceID(u.ServiceID().Value()).
		SetProviderID(u.ProviderID().String()).
		SetProvider(u.Provider()).
		SetCreatedAt(u.CreatedAt()).
		SetUpdatedAt(u.UpdatedAt()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(created), nil
}

func (r *EntUserRepository) Update(ctx context.Context, tx out.Tx, u *user.User) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.User.UpdateOneID(u.ID().Value()).
		SetProviderID(u.ProviderID().String()).
		SetUpdatedAt(u.UpdatedAt()).
		Exec(ctx)
}

func (r *EntUserRepository) Delete(ctx context.Context, tx out.Tx, u *user.User) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.User.DeleteOneID(u.ID().Value()).Exec(ctx)
}

func (r *EntUserRepository) toDomain(entUser *ent.User) *user.User {
	return user.NewUser(
		userval.NewID(entUser.ID),
		sharedval.NewServiceID(entUser.ServiceID),
		userval.NewPublicID(entUser.PublicID),
		userval.NewProviderID(entUser.ProviderID),
		entUser.Provider,
		entUser.CreatedAt,
		entUser.UpdatedAt,
	)
}
