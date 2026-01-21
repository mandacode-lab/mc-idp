package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetAttributeCmd struct {
	AttributeID attr.AttributeID
}

type GetAttributeResult struct {
	Attribute AttributeView
}

type GetAttributeService interface {
	Execute(ctx context.Context, cmd GetAttributeCmd) (*GetAttributeResult, error)
}

type getAttributeService struct {
	attrRepo repo.AttributeRepository
}

func NewGetAttributeService(attrRepo repo.AttributeRepository) GetAttributeService {
	return &getAttributeService{
		attrRepo: attrRepo,
	}
}

var _ GetAttributeService = (*getAttributeService)(nil)

func (s *getAttributeService) Execute(ctx context.Context, cmd GetAttributeCmd) (*GetAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, cmd.AttributeID)
	if err != nil {
		return nil, err
	}

	if attribute == nil {
		return nil, err
	}

	return &GetAttributeResult{
		Attribute: NewAttributeFromDomain(attribute),
	}, nil
}
