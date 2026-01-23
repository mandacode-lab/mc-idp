package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteAttributeCmd struct {
	AttributeID attr.AttributeID
}

type DeleteAttributeService interface {
	Execute(ctx context.Context, cmd DeleteAttributeCmd) error
}

type deleteAttributeService struct {
	attrRepo repo.AttributeRepository
}

func NewDeleteAttributeService(attrRepo repo.AttributeRepository) DeleteAttributeService {
	return &deleteAttributeService{
		attrRepo: attrRepo,
	}
}

var _ DeleteAttributeService = (*deleteAttributeService)(nil)

func (s *deleteAttributeService) Execute(ctx context.Context, cmd DeleteAttributeCmd) error {
	if err := s.attrRepo.Delete(ctx, cmd.AttributeID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete attribute", err)
	}

	return nil
}
