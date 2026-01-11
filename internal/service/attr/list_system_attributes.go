package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type ListSystemAttributesInput struct{}

type ListSystemAttributesResult struct {
	Attributes []*attr.Attribute
}

func (s *service) ListSystemAttributes(ctx context.Context, input ListSystemAttributesInput) (*ListSystemAttributesResult, error) {
	attributes, err := s.attrRepo.FindSystemAttributes(ctx)
	if err != nil {
		return nil, err
	}

	return &ListSystemAttributesResult{
		Attributes: attributes,
	}, nil
}
