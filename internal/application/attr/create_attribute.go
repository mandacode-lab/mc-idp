package attr

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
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
	randGen  rand.Generator
}

func NewCreateAttributeService(
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) CreateAttributeService {
	return &createAttributeService{
		attrRepo: attrRepo,
		randGen:  randGen,
	}
}

var _ CreateAttributeService = (*createAttributeService)(nil)

func (s *createAttributeService) Execute(ctx context.Context, cmd CreateAttributeCmd) (*CreateAttributeResult, error) {
	// Generate InternalID using ULID
	internalIDStr, err := s.randGen.GenerateULID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate internal ID", err)
	}
	internalID, err := attr.NewAttributeInternalID(internalIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create attribute internal ID", err)
	}

	// Generate AttributeID using ULID
	attributeIDStr, err := s.randGen.GenerateULID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate attribute ID", err)
	}
	attributeID, err := attr.NewAttributeID(attributeIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create attribute ID", err)
	}

	now := time.Now()
	attribute := attr.NewAttribute(
		internalID,
		attributeID,
		cmd.Name,
		cmd.DataType,
		cmd.System,
		now,
		now,
	)

	if err := s.attrRepo.Create(ctx, attribute); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create attribute", err)
	}

	return &CreateAttributeResult{
		Attribute: NewAttributeFromDomain(attribute),
	}, nil
}
