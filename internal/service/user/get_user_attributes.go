package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetUserAttributes(ctx context.Context, input service.GetUserAttributesCmd) (*service.GetUserAttributesResult, error) {
	// Verify user exists
	u, err := s.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("user not found")
	}

	userAttrs, err := s.userAttrRepo.FindByUserID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}

	return &service.GetUserAttributesResult{
		UserAttributes: userAttrs,
	}, nil
}
