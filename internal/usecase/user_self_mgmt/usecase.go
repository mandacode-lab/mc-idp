package userselfmgmt

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

type Usecase struct {
	userRepo       out.UserRepository
	userQueryRepo  out.UserQueryRepository
	clientVerifier out.ClientVerifier
	txManager      out.TxManager
}

func NewUsecase(
	userRepo out.UserRepository,
	userQueryRepo out.UserQueryRepository,
	clientVerifier out.ClientVerifier,
	txManager out.TxManager,
) in.UserSelfMgmtUsecase {
	return &Usecase{
		userRepo:       userRepo,
		userQueryRepo:  userQueryRepo,
		clientVerifier: clientVerifier,
		txManager:      txManager,
	}
}
