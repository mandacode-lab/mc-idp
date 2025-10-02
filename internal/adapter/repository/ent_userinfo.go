package repository

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserInfoRepository struct {
	client *ent.Client
}

func NewEntUserInfoRepository(client *ent.Client) out.UserInfoRepository {
	return &EntUserInfoRepository{client: client}
}

func (r *EntUserInfoRepository) Create(ctx context.Context, tx out.Tx, info *entity.UserInfo) (*entity.UserInfo, error) {
	entTx, err := asEntTx(tx)
	if err != nil {
		return nil, err
	}

	created, err := entTx.UserInfo.Create().
		SetID(info.UserID().Value()).
		SetNickname(info.Nickname()).
		SetEmail(info.Email()).
		SetRawData(info.RawData()).
		SetCreatedAt(info.CreatedAt()).
		SetUpdatedAt(info.UpdatedAt()).
		SetUserID(info.UserID().Value()).
		Save(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(created), nil
}

func (r *EntUserInfoRepository) Update(ctx context.Context, tx out.Tx, info *entity.UserInfo) error {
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

func (r *EntUserInfoRepository) Delete(ctx context.Context, tx out.Tx, info *entity.UserInfo) error {
	entTx, err := asEntTx(tx)
	if err != nil {
		return err
	}

	return entTx.UserInfo.DeleteOneID(info.ID().Value()).Exec(ctx)
}

func (r *EntUserInfoRepository) toDomain(entUserInfo *ent.UserInfo) *entity.UserInfo {
	return entity.NewUserInfo(
		vo.NewUserInfoID(entUserInfo.ID),
		vo.NewUserID(entUserInfo.ID),
		entUserInfo.Nickname,
		entUserInfo.Email,
		entUserInfo.RawData,
		entUserInfo.CreatedAt,
		entUserInfo.UpdatedAt,
	)
}
