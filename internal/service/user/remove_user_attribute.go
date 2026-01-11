package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type RemoveUserAttributeInput struct {
	UserID      string
	AttributeID string
}

type RemoveUserAttributeResult struct {
	Success bool
}

func (s *service) RemoveUserAttribute(ctx context.Context, input RemoveUserAttributeInput) (*RemoveUserAttributeResult, error) {
	if input.UserID == "" {
		return nil, errors.New("user ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	// Verify user attribute exists
	userAttr, err := s.userAttrRepo.FindByUserIDAndAttributeID(ctx, user.NewUserID(input.UserID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if userAttr == nil {
		return nil, errors.New("user attribute not found")
	}

	if err := s.userAttrRepo.Delete(ctx, user.NewUserID(input.UserID), attr.NewAttributeID(input.AttributeID)); err != nil {
		return nil, err
	}

	return &RemoveUserAttributeResult{
		Success: true,
	}, nil
}
