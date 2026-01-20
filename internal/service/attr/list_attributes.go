package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListAttributes implements [service.AttributeService].
func (s *Service) ListAttributes(ctx context.Context, input service.ListAttributesCmd) (*service.ListAttributesResult, error) {
	attributes, err := s.attrRepo.List(ctx)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list attributes", err)
	}

	return &service.ListAttributesResult{
		Attributes: attributes,
	}, nil
}
