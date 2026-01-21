package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type DeleteAttributeCmd struct {
	AttributeID attr.AttributeID
}

type DeleteAttributeResult struct {
	Success bool
}

type DeleteAttributeService interface {
	Execute(ctx context.Context, cmd DeleteAttributeCmd) (*DeleteAttributeResult, error)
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

func (s *deleteAttributeService) Execute(ctx context.Context, cmd DeleteAttributeCmd) (*DeleteAttributeResult, error) {
	if err := s.attrRepo.Delete(ctx, cmd.AttributeID); err != nil {
		return nil, err
	}

	return &DeleteAttributeResult{
		Success: true,
	}, nil
}
