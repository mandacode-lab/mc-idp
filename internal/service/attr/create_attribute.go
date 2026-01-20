package attr

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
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
		return nil, merr.New(merr.ErrInternalServerError, "failed to create attribute", err)
	}

	return &service.CreateAttributeResult{
		AttributeID: attribute.ID(),
	}, nil
}
