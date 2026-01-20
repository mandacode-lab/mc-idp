package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListSystemAttributes implements [service.AttributeService].
func (s *Service) ListSystemAttributes(ctx context.Context, input service.ListSystemAttributesCmd) (*service.ListSystemAttributesResult, error) {
	attributes, err := s.attrRepo.FindSystemAttributes(ctx)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list system attributes", err)
	}

	return &service.ListSystemAttributesResult{
		Attributes: attributes,
	}, nil
}
