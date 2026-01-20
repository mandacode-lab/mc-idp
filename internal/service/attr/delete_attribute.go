package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeleteAttribute implements [service.AttributeService].
func (s *Service) DeleteAttribute(ctx context.Context, input service.DeleteAttributeCmd) (*service.DeleteAttributeResult, error) {
	if err := s.attrRepo.Delete(ctx, input.AttributeID); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to delete attribute", err)
	}

	return &service.DeleteAttributeResult{
		Success: true,
	}, nil
}
