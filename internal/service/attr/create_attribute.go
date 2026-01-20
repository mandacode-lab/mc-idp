package attr

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// CreateAttribute implements [service.AttributeService].
func (s *Service) CreateAttribute(ctx context.Context, input service.CreateAttributeCmd) (*service.CreateAttributeResult, error) {
	now := time.Now()
	attribute := attr.NewAttribute(
		attr.AttributeID(""),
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
		AttributeID: attribute.ID(),
	}, nil
}
