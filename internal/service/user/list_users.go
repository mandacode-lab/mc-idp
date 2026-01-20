package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListUsers implements [service.UserService].
func (s *Service) ListUsers(ctx context.Context, input service.ListUsersCmd) (*service.ListUsersResult, error) {
	users, err := s.userRepo.List(ctx, repo.ListOptions{
		Limit:  input.Limit,
		Offset: input.Offset,
	}, &repo.UserRepositoryListFilter{
		SubjectContains: input.SubjectContains,
		PoolID:          input.PoolID,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list users", err)
	}

	return &service.ListUsersResult{
		Users: users,
	}, nil
}
