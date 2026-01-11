package attr

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type CreateAttributeInput struct {
	Name     string
	DataType string
	System   bool
}

type CreateAttributeResult struct {
	AttributeID string
}

func (s *service) CreateAttribute(ctx context.Context, input CreateAttributeInput) (*CreateAttributeResult, error) {
	if input.Name == "" {
		return nil, errors.New("attribute name is required")
	}

	if input.DataType == "" {
		return nil, errors.New("attribute data type is required")
	}

	// Validate data type
	validDataType := false
	for _, dt := range attr.AttributeDataType("").Values() {
		if dt == input.DataType {
			validDataType = true
			break
		}
	}
	if !validDataType {
		return nil, errors.New("invalid attribute data type")
	}

	// Check if attribute name already exists
	existing, err := s.attrRepo.FindByName(ctx, attr.NewAttributeName(input.Name))
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("attribute name already exists")
	}

	now := time.Now()

	id, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	attributeID := attr.NewAttributeID(id)

	attribute := attr.NewAttribute(
		attributeID,
		attr.NewAttributeName(input.Name),
		attr.AttributeDataType(input.DataType),
		input.System,
		now,
		now,
	)

	if err := s.attrRepo.Create(ctx, attribute); err != nil {
		return nil, err
	}

	return &CreateAttributeResult{
		AttributeID: string(attributeID),
	}, nil
}
