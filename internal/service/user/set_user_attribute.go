package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// SetUserAttribute implements [service.UserService].
func (s *Service) SetUserAttribute(ctx context.Context, input service.SetUserAttributeCmd) error {
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return merr.New(merr.ErrNotFound, "user not found", nil)
	}

	u.SetAttribute(input.AttributeID, input.Value)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to set user attribute", err)
	}

	return nil
}
