package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListSystemAttributes implements [service.AttributeService].
func (s *Service) ListSystemAttributes(ctx context.Context, input service.ListSystemAttributesCmd) (*service.ListSystemAttributesResult, error) {
	attributes, err := s.attrRepo.FindSystemAttributes(ctx)
	if err != nil {
		return nil, err
	}

	return &service.ListSystemAttributesResult{
		Attributes: attributes,
	}, nil
}
