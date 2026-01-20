package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListAttributes implements [service.AttributeService].
func (s *Service) ListAttributes(ctx context.Context, input service.ListAttributesCmd) (*service.ListAttributesResult, error) {
	attributes, err := s.attrRepo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &service.ListAttributesResult{
		Attributes: attributes,
	}, nil
}
