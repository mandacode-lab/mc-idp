package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteUserCmd struct {
	UserID user.UserInternalID
}

type DeleteUserService interface {
	Execute(ctx context.Context, cmd DeleteUserCmd) error
}

type deleteUserService struct {
	userRepo repo.UserRepository
}

var _ DeleteUserService = (*deleteUserService)(nil)

func NewDeleteUserService(userRepo repo.UserRepository) DeleteUserService {
	return &deleteUserService{
		userRepo: userRepo,
	}
}

func (s *deleteUserService) Execute(ctx context.Context, cmd DeleteUserCmd) error {
	if err := s.userRepo.Delete(ctx, cmd.UserID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete user", err)
	}

	return nil
}
