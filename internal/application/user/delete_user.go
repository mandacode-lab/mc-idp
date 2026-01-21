package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteUserCmd struct {
	UserID user.UserID
}

type DeleteUserResult struct {
	Success bool
}

type DeleteUserService interface {
	Execute(ctx context.Context, cmd DeleteUserCmd) (*DeleteUserResult, error)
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

func (s *deleteUserService) Execute(ctx context.Context, cmd DeleteUserCmd) (*DeleteUserResult, error) {
	if err := s.userRepo.Delete(ctx, cmd.UserID); err != nil {
		return nil, err
	}

	return &DeleteUserResult{
		Success: true,
	}, nil
}
