package attr

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) CreateAttribute(ctx context.Context, input service.CreateAttributeCmd) (*service.CreateAttributeResult, error) {
	// Check if attribute name already exists
	existing, err := s.attrRepo.FindByName(ctx, input.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("attribute name already exists")
	}

	now := time.Now()

	id, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	attributeID := attr.NewAttributeID(id)

	attribute := attr.NewAttribute(
		attributeID,
		input.Name,
		input.DataType,
		input.System,
		now,
		now,
	)

	if err := s.attrRepo.Create(ctx, attribute); err != nil {
		return nil, err
	}

	return &service.CreateAttributeResult{
		AttributeID: attributeID,
	}, nil
}
