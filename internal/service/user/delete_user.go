package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type DeleteUserInput struct {
	UserID string
}

type DeleteUserResult struct {
	Success bool
}

func (s *service) DeleteUser(ctx context.Context, input DeleteUserInput) (*DeleteUserResult, error) {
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

	return &DeleteUserResult{
		Success: true,
	}, nil
}
