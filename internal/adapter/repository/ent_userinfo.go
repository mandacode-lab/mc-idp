package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userinfo"
	userinfoval "github.com/mandacode-com/mandacode-idp/internal/domain/userinfo/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserInfoRepository struct {
	client *ent.Client
}

func NewEntUserInfoRepository(client *ent.Client) out.UserInfoRepository {
	return &EntUserInfoRepository{client: client}
}

func (r *EntUserInfoRepository) Create(ctx context.Context, tx out.Tx, info *userinfo.UserInfo) (*userinfo.UserInfo, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.UserInfo.Create().
		SetPublicID(info.PublicID().Value()).
		SetNickname(info.Nickname()).
		SetEmail(info.Email()).
		SetRawData(info.RawData()).
		SetCreatedAt(info.CreatedAt()).
		SetUpdatedAt(info.UpdatedAt()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(created), nil
}

func (r *EntUserInfoRepository) Update(ctx context.Context, tx out.Tx, info *userinfo.UserInfo) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.UserInfo.UpdateOneID(info.ID().Value()).
		SetNickname(info.Nickname()).
		SetEmail(info.Email()).
		SetRawData(info.RawData()).
		SetUpdatedAt(info.UpdatedAt()).
		Exec(ctx)
}

func (r *EntUserInfoRepository) FindByID(ctx context.Context, id userinfoval.ID) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Get(ctx, id.Value())
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoRepository) Delete(ctx context.Context, tx out.Tx, info *userinfo.UserInfo) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.UserInfo.DeleteOneID(info.ID().Value()).Exec(ctx)
}

func (r *EntUserInfoRepository) toDomain(entUserInfo *ent.UserInfo) *userinfo.UserInfo {
	return userinfo.NewUserInfo(
		userinfoval.NewID(entUserInfo.ID),
		userinfoval.NewPublicID(entUserInfo.PublicID),
		entUserInfo.Nickname,
		entUserInfo.Email,
		entUserInfo.RawData,
		entUserInfo.CreatedAt,
		entUserInfo.UpdatedAt,
	)
}