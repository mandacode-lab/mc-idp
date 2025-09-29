package usermgmt

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	userRepo          out.UserRepository
	userQueryRepo     out.UserQueryRepository
	userInfoRepo      out.UserInfoRepository
	userInfoQueryRepo out.UserInfoQueryRepository
	txManager         out.TxManager
}

func NewUsecase(
	userRepo out.UserRepository,
	userQueryRepo out.UserQueryRepository,
	userInfoRepo out.UserInfoRepository,
	userInfoQueryRepo out.UserInfoQueryRepository,
	txManager out.TxManager,
) in.UserManagementUsecase {
	return &Usecase{
		userRepo:          userRepo,
		userQueryRepo:     userQueryRepo,
		userInfoRepo:      userInfoRepo,
		userInfoQueryRepo: userInfoQueryRepo,
		txManager:         txManager,
	}
}
