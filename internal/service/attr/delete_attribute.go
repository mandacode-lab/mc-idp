package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeleteAttribute implements [service.AttributeService].
func (s *Service) DeleteAttribute(ctx context.Context, input service.DeleteAttributeCmd) (*service.DeleteAttributeResult, error) {
	if err := s.attrRepo.Delete(ctx, input.AttributeID); err != nil {
		return nil, err
	}

	return &service.DeleteAttributeResult{
		Success: true,
	}, nil
}
