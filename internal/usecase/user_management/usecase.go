package user_management

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	userRepo          out.UserRepository
	userQueryRepo     out.UserQueryRepository
	userInfoQueryRepo out.UserInfoQueryRepository
	txManager         out.TransactionManager
}

func NewUsecase(
	userRepo out.UserRepository,
	userQueryRepo out.UserQueryRepository,
	userInfoQueryRepo out.UserInfoQueryRepository,
	txManager out.TransactionManager,
) in.UserManagementUsecase {
	return &Usecase{
		userRepo:          userRepo,
		userQueryRepo:     userQueryRepo,
		userInfoQueryRepo: userInfoQueryRepo,
		txManager:         txManager,
	}
}
