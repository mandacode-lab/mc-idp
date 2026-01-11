package user

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type SetUserAttributeInput struct {
	UserID      string
	AttributeID string
	Value       []byte
}

type SetUserAttributeResult struct {
	Success bool
}

func (s *service) SetUserAttribute(ctx context.Context, input SetUserAttributeInput) (*SetUserAttributeResult, error) {
	if input.UserID == "" {
		return nil, errors.New("user ID is required")
	}

	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	// Verify user exists
	u, err := s.userRepo.FindByID(ctx, user.NewUserID(input.UserID))
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, errors.New("user not found")
	}

	// Verify attribute exists
	attribute, err := s.attrRepo.FindByID(ctx, attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	now := time.Now()

	// Check if user attribute already exists
	existing, err := s.userAttrRepo.FindByUserIDAndAttributeID(ctx, user.NewUserID(input.UserID), attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		// Update existing
		updatedUserAttr := user.NewUserAttribute(
			user.NewUserID(input.UserID),
			attr.NewAttributeID(input.AttributeID),
			input.Value,
			existing.CreatedAt(),
			now,
		)

		if err := s.userAttrRepo.Update(ctx, updatedUserAttr); err != nil {
			return nil, err
		}
	} else {
		// Create new
		userAttr := user.NewUserAttribute(
			user.NewUserID(input.UserID),
			attr.NewAttributeID(input.AttributeID),
			input.Value,
			now,
			now,
		)

		if err := s.userAttrRepo.Create(ctx, userAttr); err != nil {
			return nil, err
		}
	}

	return &SetUserAttributeResult{
		Success: true,
	}, nil
}
