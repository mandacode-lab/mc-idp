package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) ListUsers(ctx context.Context, input service.ListUsersCmd) (*service.ListUsersResult, error) {
	users, err := s.userRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &service.ListUsersResult{
		Users: users,
	}, nil
}
