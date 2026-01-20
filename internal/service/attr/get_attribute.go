package attr

import (
	"context"
	"errors"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) GetAttribute(ctx context.Context, input service.GetAttributeCmd) (*service.GetAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, input.AttributeID)
	if err != nil {
		return nil, err
	}

	if attribute == nil {
		return nil, errors.New("attribute not found")
	}

	return &service.GetAttributeResult{
		Attribute: attribute,
	}, nil
}
