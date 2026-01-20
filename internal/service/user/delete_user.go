package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteUser(ctx context.Context, input service.DeleteUserCmd) (*service.DeleteUserResult, error) {
	if input.UserID == "" {
		return nil, errors.New("user ID is required")
	}

	u, err := s.userRepo.FindByID(ctx, user.NewUserID(input.UserID))
	if err != nil {
		return nil, err
	}

	if u == nil {
		return nil, errors.New("user not found")
	}

	// Delete all user attributes first
	userID := user.NewUserID(input.UserID)
	if err := s.userAttrRepo.DeleteByUserID(ctx, userID); err != nil {
		return nil, err
	}

	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return nil, err
	}

	return &service.DeleteUserResult{
		Success: true,
	}, nil
}
