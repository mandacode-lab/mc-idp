package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type ListUsersInput struct{}

type ListUsersResult struct {
	Users []*user.User
}

func (s *service) ListUsers(ctx context.Context, input ListUsersInput) (*ListUsersResult, error) {
	users, err := s.userRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListUsersResult{
		Users: users,
	}, nil
}
