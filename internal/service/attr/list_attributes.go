package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type ListAttributesInput struct{}

type ListAttributesResult struct {
	Attributes []*attr.Attribute
}

func (s *service) ListAttributes(ctx context.Context, input ListAttributesInput) (*ListAttributesResult, error) {
	attributes, err := s.attrRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListAttributesResult{
		Attributes: attributes,
	}, nil
}
