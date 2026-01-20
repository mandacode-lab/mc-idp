package user

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) RemoveUserAttribute(ctx context.Context, input service.RemoveUserAttributeCmd) (*service.RemoveUserAttributeResult, error) {
	// Verify user attribute exists
	userAttr, err := s.userAttrRepo.FindByUserIDAndAttributeID(ctx, input.UserID, input.AttributeID)
	if err != nil {
		return nil, err
	}
	if userAttr == nil {
		return nil, errors.New("user attribute not found")
	}

	if err := s.userAttrRepo.Delete(ctx, input.UserID, input.AttributeID); err != nil {
		return nil, err
	}

	return &service.RemoveUserAttributeResult{
		Success: true,
	}, nil
}
