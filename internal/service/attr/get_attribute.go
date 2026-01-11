package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type GetAttributeInput struct {
	AttributeID string
}

type GetAttributeResult struct {
	Attribute *attr.Attribute
}

func (s *service) GetAttribute(ctx context.Context, input GetAttributeInput) (*GetAttributeResult, error) {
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

	return &GetAttributeResult{
		Attribute: attribute,
	}, nil
}
