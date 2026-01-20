package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetUser implements [service.UserService].
func (s *Service) GetUser(ctx context.Context, input service.GetUserCmd) (*service.GetUserResult, error) {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return nil, merr.New(merr.ErrNotFound, "user not found", nil)
	}

	return &service.GetUserResult{
		User: u,
	}, nil
}
