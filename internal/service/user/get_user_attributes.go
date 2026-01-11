package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type GetUserAttributesInput struct {
	UserID string
}

type GetUserAttributesResult struct {
	UserAttributes []*user.UserAttribute
}

func (s *service) GetUserAttributes(ctx context.Context, input GetUserAttributesInput) (*GetUserAttributesResult, error) {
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

	return &GetUserAttributesResult{
		UserAttributes: userAttrs,
	}, nil
}
