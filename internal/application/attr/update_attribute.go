package attr

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UpdateAttributeCmd struct {
	AttributeID attr.AttributeID
	Name        *attr.AttributeName
	DataType    *attr.AttributeDataType
	System      *bool
}

type UpdateAttributeResult struct {
	Attribute *attr.Attribute
}

type UpdateAttributeService interface {
	Execute(ctx context.Context, cmd UpdateAttributeCmd) (*UpdateAttributeResult, error)
}

type updateAttributeService struct {
	attrRepo repo.AttributeRepository
}

func NewUpdateAttributeService(attrRepo repo.AttributeRepository) UpdateAttributeService {
	return &updateAttributeService{
		attrRepo: attrRepo,
	}
}

var _ UpdateAttributeService = (*updateAttributeService)(nil)

func (s *updateAttributeService) Execute(ctx context.Context, cmd UpdateAttributeCmd) (*UpdateAttributeResult, error) {
	attribute, err := s.attrRepo.FindByID(ctx, cmd.AttributeID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find attribute", err)
	}

	if attribute == nil {
		return nil, merr.New(merr.ErrNotFound, "attribute not found", nil)
	}

	if cmd.Name != nil {
		attribute.UpdateName(*cmd.Name)
	}

	if cmd.DataType != nil {
		attribute.UpdateDataType(*cmd.DataType)
	}

	if cmd.System != nil {
		attribute.UpdateSystem(*cmd.System)
	}

	if err := s.attrRepo.Update(ctx, attribute); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to update attribute", err)
	}

	return &UpdateAttributeResult{
		Attribute: attribute,
	}, nil
}
