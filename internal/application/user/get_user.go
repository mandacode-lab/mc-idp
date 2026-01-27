package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetUserCmd struct {
	Subject user.Subject
}

type GetUserResult struct {
	User UserView
}

type GetUserService interface {
	Execute(ctx context.Context, cmd GetUserCmd) (*GetUserResult, error)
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

func (s *getUserService) Execute(ctx context.Context, cmd GetUserCmd) (*GetUserResult, error) {
	fullUser, err := s.userRepo.FindFullBySubject(ctx, cmd.Subject)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if fullUser == nil {
		return nil, merr.New(merr.ErrNotFound, "user not found", nil)
	}

	return &GetUserResult{
		User: NewUserFromDomain(fullUser.User, fullUser.Pool),
	}, nil
}
