package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type SetUserAttributeCmd struct {
	Subject     user.Subject
	AttributeID attr.AttributeID
	Value       user.AttributeValue
}

type SetUserAttributeService interface {
	Execute(ctx context.Context, cmd SetUserAttributeCmd) error
}

type setUserAttributeService struct {
	userRepo repo.UserRepository
	attrRepo repo.AttributeRepository
}

var _ SetUserAttributeService = (*setUserAttributeService)(nil)

func NewSetUserAttributeService(
	userRepo repo.UserRepository,
	attrRepo repo.AttributeRepository,
) *setUserAttributeService {
	return &setUserAttributeService{
		userRepo: userRepo,
		attrRepo: attrRepo,
	}
}

func (s *setUserAttributeService) Execute(ctx context.Context, cmd SetUserAttributeCmd) error {
	// Find attribute to get internal ID
	attribute, err := s.attrRepo.FindByID(ctx, cmd.AttributeID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find attribute", err)
	}
	if attribute == nil {
		return merr.New(merr.ErrNotFound, "attribute not found", nil)
	}

	u, err := s.userRepo.FindBySubject(ctx, cmd.Subject)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return merr.New(merr.ErrNotFound, "user not found", nil)
	}

	u.SetAttribute(attribute.InternalID(), cmd.Value)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update user", err)
	}

	return nil
}
