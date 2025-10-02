package in

import (
	"context"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type DeleteSelfRequest struct {
	ClientAppID     string
	ClientAppSecret []byte
	UserID          vo.UserPublicID
}

type UserSelfMgmtUsecase interface {
	DeleteSelf(ctx context.Context, req *DeleteSelfRequest) error
}
