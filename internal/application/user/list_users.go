package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListUsersCmd struct {
	SubjectContains *string
	PoolID          *pool.PoolID
	Limit           int
	Offset          int
}

type ListUsersResult struct {
	Users []UserView
}

type ListUsersService interface {
	Execute(ctx context.Context, cmd ListUsersCmd) (*ListUsersResult, error)
}

type listUsersService struct {
	userRepo repo.UserRepository
	poolRepo repo.PoolRepository
}

var _ ListUsersService = (*listUsersService)(nil)

func NewListUsersService(userRepo repo.UserRepository, poolRepo repo.PoolRepository) ListUsersService {
	return &listUsersService{
		userRepo: userRepo,
		poolRepo: poolRepo,
	}
}

func (s *listUsersService) Execute(ctx context.Context, cmd ListUsersCmd) (*ListUsersResult, error) {
	// Convert PoolID to InternalPoolID if provided
	var internalPoolID *pool.PoolInternalID
	if cmd.PoolID != nil {
		p, err := s.poolRepo.FindByPoolID(ctx, *cmd.PoolID)
		if err != nil {
			return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
		}
		if p == nil {
			return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
		}
		id := p.InternalID()
		internalPoolID = &id
	}

	users, err := s.userRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.UserRepositoryListFilter{
		SubjectContains: cmd.SubjectContains,
		PoolID:          internalPoolID,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list users", err)
	}

	return &ListUsersResult{
		Users: NewUserSliceFromDomain(users),
	}, nil
}
