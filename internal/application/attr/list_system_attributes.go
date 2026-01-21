package attr

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListSystemAttributesCmd struct {
	NameContains *string
	DataType     *attr.AttributeDataType
	Limit        int
	Offset       int
}

type ListSystemAttributesResult struct {
	Attributes []AttributeView
}

type ListSystemAttributesService interface {
	Execute(ctx context.Context, cmd ListSystemAttributesCmd) (*ListSystemAttributesResult, error)
}

type listSystemAttributesService struct {
	attrRepo repo.AttributeRepository
}

func NewListSystemAttributesService(attrRepo repo.AttributeRepository) ListSystemAttributesService {
	return &listSystemAttributesService{
		attrRepo: attrRepo,
	}
}

var _ ListSystemAttributesService = (*listSystemAttributesService)(nil)

func (s *listSystemAttributesService) Execute(ctx context.Context, cmd ListSystemAttributesCmd) (*ListSystemAttributesResult, error) {
	system := true
	attributes, err := s.attrRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.AttributeRepositoryListFilter{
		System:       &system,
		NameContains: cmd.NameContains,
		DataType:     cmd.DataType,
	})
	if err != nil {
		return nil, err
	}

	return &ListSystemAttributesResult{
		Attributes: NewAttributeSliceFromDomain(attributes),
	}, nil
}
