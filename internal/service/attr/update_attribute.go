package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type UpdateAttributeInput struct {
	AttributeID string
	Name        *string
	DataType    *string
	System      *bool
}

type UpdateAttributeResult struct {
	Attribute *attr.Attribute
}

func (s *service) UpdateAttribute(ctx context.Context, input UpdateAttributeInput) (*UpdateAttributeResult, error) {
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
		if *input.DataType == "" {
			return nil, errors.New("attribute data type cannot be empty")
		}

		// Validate data type
		validDataType := false
		for _, dt := range attr.AttributeDataType("").Values() {
			if dt == *input.DataType {
				validDataType = true
				break
			}
		}
		if !validDataType {
			return nil, errors.New("invalid attribute data type")
		}

		attribute.UpdateDataType(attr.AttributeDataType(*input.DataType))
	}

	if input.System != nil {
		attribute.UpdateSystem(*input.System)
	}

	if err := s.attrRepo.Update(ctx, attribute); err != nil {
		return nil, err
	}

	return &UpdateAttributeResult{
		Attribute: attribute,
	}, nil
}
