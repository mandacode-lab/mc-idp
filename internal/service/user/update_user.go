package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UpdateUserInput struct {
	UserID string
	// User entity has no mutable fields besides timestamps
	// This is a placeholder for future fields
}

type UpdateUserResult struct {
	User *user.User
}

func (s *service) UpdateUser(ctx context.Context, input UpdateUserInput) (*UpdateUserResult, error) {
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

	return &UpdateUserResult{
		User: u,
	}, nil
}
