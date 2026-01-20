package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetAttribute implements [service.AttributeService].
func (s *Service) GetAttribute(ctx context.Context, input service.GetAttributeCmd) (*service.GetAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find attribute", err)
	}

	if attribute == nil {
		return nil, merr.New(merr.ErrNotFound, "attribute not found", nil)
	}

	return &service.GetAttributeResult{
		Attribute: attribute,
	}, nil
}
