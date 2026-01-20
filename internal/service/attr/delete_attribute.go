package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) DeleteAttribute(ctx context.Context, input service.DeleteAttributeCmd) (*service.DeleteAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}

	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	if err := s.attrRepo.Delete(ctx, input.AttributeID); err != nil {
		return nil, err
	}

	return &service.DeleteAttributeResult{
		Success: true,
	}, nil
}
