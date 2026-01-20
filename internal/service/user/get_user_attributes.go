package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetUserAttributes(ctx context.Context, input service.GetUserAttributesCmd) (*service.GetUserAttributesResult, error) {
	if input.UserID == "" {
		return nil, errors.New("user ID is required")
	}

	// Verify user exists
	u, err := s.userRepo.FindByID(ctx, user.NewUserID(input.UserID))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("user not found")
	}

	userAttrs, err := s.userAttrRepo.FindByUserID(ctx, user.NewUserID(input.UserID))
	if err != nil {
		return nil, err
	}

	return &service.GetUserAttributesResult{
		UserAttributes: userAttrs,
	}, nil
}
