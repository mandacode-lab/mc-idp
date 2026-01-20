package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdateUser(ctx context.Context, input service.UpdateUserCmd) (*service.UpdateUserResult, error) {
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

	// Currently no fields to update on User entity
	// This method exists for future extensibility

	if err := s.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}

	return &service.UpdateUserResult{
		User: u,
	}, nil
}
