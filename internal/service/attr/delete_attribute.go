package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteAttribute(ctx context.Context, input service.DeleteAttributeCmd) (*service.DeleteAttributeResult, error) {
	if input.AttributeID == "" {
		return nil, errors.New("attribute ID is required")
	}

	attribute, err := s.attrRepo.FindByID(ctx, attr.NewAttributeID(input.AttributeID))
	if err != nil {
		return nil, err
	}

	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	if err := s.attrRepo.Delete(ctx, attr.NewAttributeID(input.AttributeID)); err != nil {
		return nil, err
	}

	return &service.DeleteAttributeResult{
		Success: true,
	}, nil
}
