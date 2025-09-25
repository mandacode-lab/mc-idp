package repository

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/mandacode-com/mandacode-idp/ent"
	entuser "github.com/mandacode-com/mandacode-idp/ent/user"
	entuserinfo "github.com/mandacode-com/mandacode-idp/ent/userinfo"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userinfo"
	userinfoval "github.com/mandacode-com/mandacode-idp/internal/domain/userinfo/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type EntUserInfoQueryRepository struct {
	client *ent.Client
}

func NewEntUserInfoQueryRepository(client *ent.Client) out.UserInfoQueryRepository {
	return &EntUserInfoQueryRepository{client: client}
}

func (r *EntUserInfoQueryRepository) FindByID(ctx context.Context, id userinfoval.ID) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Get(ctx, id.Value())
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoQueryRepository) FindByPublicID(ctx context.Context, publicID userinfoval.PublicID) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Query().
		Where(entuserinfo.PublicID(publicID.Value())).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoQueryRepository) FindByUserID(ctx context.Context, userID userval.ID) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Query().
		Where(entuserinfo.HasUserWith(entuser.ID(userID.Value()))).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoQueryRepository) FindByEmail(ctx context.Context, email string) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Query().
		Where(entuserinfo.Email(email)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoQueryRepository) FindByNickname(ctx context.Context, nickname string) (*userinfo.UserInfo, error) {
	entUserInfo, err := r.client.UserInfo.Query().
		Where(entuserinfo.Nickname(nickname)).
		Only(ctx)
	if err != nil {
		return nil, err
	}

	return r.toDomain(entUserInfo), nil
}

func (r *EntUserInfoQueryRepository) List(ctx context.Context, filter *out.UserInfoListFilter, options *out.UserInfoListOptions) ([]*userinfo.UserInfo, int, error) {
	query := r.client.UserInfo.Query()

	// Apply filters
	if filter.UserID != nil {
		query = query.Where(entuserinfo.HasUserWith(entuser.ID(filter.UserID.Value())))
	}
	if filter.Email != nil {
		query = query.Where(entuserinfo.Email(*filter.Email))
	}
	if filter.Nickname != nil {
		query = query.Where(entuserinfo.Nickname(*filter.Nickname))
	}

	// Apply ordering
	switch options.Order {
	case out.UserInfoListOrderNicknameAsc:
		query = query.Order(entuserinfo.ByNickname(sql.OrderAsc()))
	case out.UserInfoListOrderNicknameDesc:
		query = query.Order(entuserinfo.ByNickname(sql.OrderDesc()))
	default:
		query = query.Order(entuserinfo.ByCreatedAt(sql.OrderDesc()))
	}

	// Get total count
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and get results
	entUserInfos, err := query.
		Offset(options.Offset).
		Limit(options.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Convert to domain objects
	userInfos := make([]*userinfo.UserInfo, len(entUserInfos))
	for i, entUserInfo := range entUserInfos {
		userInfos[i] = r.toDomain(entUserInfo)
	}

	return userInfos, total, nil
}

func (r *EntUserInfoQueryRepository) toDomain(entUserInfo *ent.UserInfo) *userinfo.UserInfo {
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
