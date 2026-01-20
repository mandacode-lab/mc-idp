package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// RemoveUserAttribute implements [service.UserService].
func (s *Service) RemoveUserAttribute(ctx context.Context, input service.RemoveUserAttributeCmd) error {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return merr.New(merr.ErrNotFound, "user not found", nil)
	}

	u.RemoveAttribute(input.AttributeID)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to remove user attribute", err)
	}

	return nil
}
