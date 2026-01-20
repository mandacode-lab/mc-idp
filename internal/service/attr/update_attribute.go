package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) UpdateAttribute(ctx context.Context, input service.UpdateAttributeCmd) (*service.UpdateAttributeResult, error) {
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

	if input.Name != nil {
		if *input.Name == "" {
			return nil, errors.New("attribute name cannot be empty")
		}

		// Check if new name already exists
		existing, err := s.attrRepo.FindByName(ctx, attr.NewAttributeName(*input.Name))
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, errors.New("attribute name already exists")
		}

		attribute.UpdateName(attr.NewAttributeName(*input.Name))
	}

	if input.DataType != nil {
		dataType, err := attr.NewAttributeDataType(*input.DataType)
		if err != nil {
			return nil, err
		}
		attribute.UpdateDataType(dataType)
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
