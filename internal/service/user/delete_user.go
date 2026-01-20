package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteUser(ctx context.Context, input service.DeleteUserCmd) (*service.DeleteUserResult, error) {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	if u == nil {
		return nil, errors.New("user not found")
	}

	// Delete all user attributes first
	if err := s.userAttrRepo.DeleteByUserID(ctx, input.UserID); err != nil {
		return nil, err
	}

	if err := s.userRepo.Delete(ctx, input.UserID); err != nil {
		return nil, err
	}

	return &service.DeleteUserResult{
		Success: true,
	}, nil
}
