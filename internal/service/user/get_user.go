package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type GetUserInput struct {
	UserID string
}

type GetUserResult struct {
	User *user.User
}

func (s *service) GetUser(ctx context.Context, input GetUserInput) (*GetUserResult, error) {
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

	return &GetUserResult{
		User: u,
	}, nil
}
