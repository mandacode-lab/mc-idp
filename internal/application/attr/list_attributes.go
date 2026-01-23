package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type ListAttributesCmd struct {
	NameContains *string
	DataType     *attr.AttributeDataType
	Limit        int
	Offset       int
}

type ListAttributesResult struct {
	Attributes []AttributeView
}

type ListAttributesService interface {
	Execute(ctx context.Context, cmd ListAttributesCmd) (*ListAttributesResult, error)
}

type listAttributesService struct {
	attrRepo repo.AttributeRepository
}

func NewListAttributesService(attrRepo repo.AttributeRepository) ListAttributesService {
	return &listAttributesService{
		attrRepo: attrRepo,
	}
}

var _ ListAttributesService = (*listAttributesService)(nil)

func (s *listAttributesService) Execute(ctx context.Context, cmd ListAttributesCmd) (*ListAttributesResult, error) {
	attributes, err := s.attrRepo.List(ctx, repo.ListOptions{
		Limit:  cmd.Limit,
		Offset: cmd.Offset,
	}, &repo.AttributeRepositoryListFilter{
		NameContains: cmd.NameContains,
		DataType:     cmd.DataType,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list attributes", err)
	}

	return &ListAttributesResult{
		Attributes: NewAttributeSliceFromDomain(attributes),
	}, nil
}
