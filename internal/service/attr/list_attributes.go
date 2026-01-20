package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// ListAttributes implements [service.AttributeService].
func (s *Service) ListAttributes(ctx context.Context, input service.ListAttributesCmd) (*service.ListAttributesResult, error) {
	attributes, err := s.attrRepo.List(ctx, repo.ListOptions{
		Limit:  input.Limit,
		Offset: input.Offset,
	}, &repo.AttributeRepositoryListFilter{
		NameContains: input.NameContains,
		DataType:     input.DataType,
	})
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to list attributes", err)
	}

	return &service.ListAttributesResult{
		Attributes: attributes,
	}, nil
}
