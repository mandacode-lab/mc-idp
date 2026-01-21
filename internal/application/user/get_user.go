package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetUserCmd struct {
	UserID user.UserID
}

type GetUserService interface {
	Execute(ctx context.Context, cmd GetUserCmd) (*user.User, error)
}

type getUserService struct {
	userRepo repo.UserRepository
}

var _ GetUserService = (*getUserService)(nil)

func NewGetUserService(userRepo repo.UserRepository) GetUserService {
	return &getUserService{
		userRepo: userRepo,
	}
}

func (s *getUserService) Execute(ctx context.Context, cmd GetUserCmd) (*user.User, error) {
	return s.userRepo.FindByID(ctx, cmd.UserID)
}
