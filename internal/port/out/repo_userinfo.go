package out

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/entity"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserInfoListFilter struct {
	UserID   *vo.UserID
	Email    *string
	Nickname *string
}

type UserInfoListOrder string

const (
	UserInfoListOrderNicknameAsc  UserInfoListOrder = "nickname_asc"
	UserInfoListOrderNicknameDesc UserInfoListOrder = "nickname_desc"
)

type UserInfoListOptions struct {
	Limit  int
	Offset int
	Order  UserInfoListOrder
}

type UserInfoRepository interface {
	Create(ctx context.Context, tx Tx, info *entity.UserInfo) (*entity.UserInfo, error)
	Update(ctx context.Context, tx Tx, info *entity.UserInfo) error
	Delete(ctx context.Context, tx Tx, info *entity.UserInfo) error
}

type UserInfoQueryRepository interface {
	FindByID(ctx context.Context, id vo.UserInfoID) (*entity.UserInfo, error)
	FindByUserID(ctx context.Context, userID vo.UserID) (*entity.UserInfo, error)
	FindByEmail(ctx context.Context, email string) (*entity.UserInfo, error)
	FindByNickname(ctx context.Context, nickname string) (*entity.UserInfo, error)
	List(ctx context.Context, filter *UserInfoListFilter, options *UserInfoListOptions) ([]*entity.UserInfo, int, error)
}
