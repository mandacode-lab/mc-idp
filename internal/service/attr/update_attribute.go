package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// UpdateAttribute implements [service.AttributeService].
func (s *Service) UpdateAttribute(ctx context.Context, input service.UpdateAttributeCmd) (*service.UpdateAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find attribute", err)
	}

	if attribute == nil {
		return nil, merr.New(merr.ErrNotFound, "attribute not found", nil)
	}

	if input.Name != nil {
		attribute.UpdateName(*input.Name)
	}

	if input.DataType != nil {
		attribute.UpdateDataType(*input.DataType)
	}

	if input.System != nil {
		attribute.UpdateSystem(*input.System)
	}

	if err := s.attrRepo.Update(ctx, attribute); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update attribute", err)
	}

	return &service.UpdateAttributeResult{
		Attribute: attribute,
	}, nil
}
