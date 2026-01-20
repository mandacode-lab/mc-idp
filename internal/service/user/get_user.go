package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetUser(ctx context.Context, input service.GetUserCmd) (*service.GetUserResult, error) {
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

	return &service.GetUserResult{
		User: u,
	}, nil
}
