package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetUserAttributes implements [service.UserService].
func (s *Service) GetUserAttributes(ctx context.Context, input service.GetUserAttributesCmd) (*service.GetUserAttributesResult, error) {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return nil, merr.New(merr.ErrNotFound, "user not found", nil)
	}

	return &service.GetUserAttributesResult{
		UserAttributes: u.GetAttributes(),
	}, nil
}
