package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// UpdateAttribute implements [service.AttributeService].
func (s *Service) UpdateAttribute(ctx context.Context, input service.UpdateAttributeCmd) (*service.UpdateAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		attribute.UpdateName(*input.Name)
	}

	if input.DataType != nil {
		attribute.UpdateDataType(*input.DataType)
	}

	if input.System != nil {
		attribute.UpdateSystem(*input.System)
	}

	if err := s.attrRepo.Update(ctx, attribute); err != nil {
		return nil, err
	}

	return &service.UpdateAttributeResult{
		Attribute: attribute,
	}, nil
}
