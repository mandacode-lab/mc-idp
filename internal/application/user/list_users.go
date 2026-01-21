package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListUsersCmd struct {
	SubjectContains *string
	PoolID          *pool.PoolID
	Limit           int
	Offset          int
}

type ListUsersResult struct {
	Users []*user.User
}

type ListUsersService interface {
	Execute(ctx context.Context, cmd ListUsersCmd) (*ListUsersResult, error)
}

type listUsersService struct {
	userRepo repo.UserRepository
}

var _ ListUsersService = (*listUsersService)(nil)

func NewListUsersService(userRepo repo.UserRepository) ListUsersService {
	return &listUsersService{
		userRepo: userRepo,
	}
}

func (s *listUsersService) Execute(ctx context.Context, cmd ListUsersCmd) (*ListUsersResult, error) {
	users, err := s.userRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.UserRepositoryListFilter{
		SubjectContains: cmd.SubjectContains,
		PoolID:          cmd.PoolID,
	})
	if err != nil {
		return nil, err
	}

	return &ListUsersResult{
		Users: users,
	}, nil
}
