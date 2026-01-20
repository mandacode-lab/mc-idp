package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeleteUser implements [service.UserService].
func (s *Service) DeleteUser(ctx context.Context, input service.DeleteUserCmd) (*service.DeleteUserResult, error) {
	if err := s.userRepo.Delete(ctx, input.UserID); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to delete user", err)
	}

	return &service.DeleteUserResult{
		Success: true,
	}, nil
}
