package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetAttribute implements [service.AttributeService].
func (s *Service) GetAttribute(ctx context.Context, input service.GetAttributeCmd) (*service.GetAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}

	return &service.GetAttributeResult{
		Attribute: attribute,
	}, nil
}
