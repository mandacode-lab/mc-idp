package attr

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateAttributeCmd struct {
	Name     attr.AttributeName
	DataType attr.AttributeDataType
	System   bool
}

type CreateAttributeResult struct {
	Attribute AttributeView
}

type CreateAttributeService interface {
	Execute(ctx context.Context, cmd CreateAttributeCmd) (*CreateAttributeResult, error)
}

type createAttributeService struct {
	attrRepo repo.AttributeRepository
}

func NewCreateAttributeService(attrRepo repo.AttributeRepository) CreateAttributeService {
	return &createAttributeService{
		attrRepo: attrRepo,
	}
}

var _ CreateAttributeService = (*createAttributeService)(nil)

func (s *createAttributeService) Execute(ctx context.Context, cmd CreateAttributeCmd) (*CreateAttributeResult, error) {
	now := time.Now()
	attribute := attr.NewAttribute(
		attr.AttributeID(""),
		cmd.Name,
		cmd.DataType,
		cmd.System,
		now,
		now,
	)

	if err := s.attrRepo.Create(ctx, attribute); err != nil {
		return nil, err
	}

	return &CreateAttributeResult{
		Attribute: NewAttributeFromDomain(attribute),
	}, nil
}
