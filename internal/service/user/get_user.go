package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetUser(ctx context.Context, input service.GetUserCmd) (*service.GetUserResult, error) {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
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
