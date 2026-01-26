package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveUserAttributeCmd struct {
	Subject     user.Subject
	AttributeID attr.AttributeID
}

type RemoveUserAttributeService interface {
	Execute(ctx context.Context, cmd RemoveUserAttributeCmd) error
}

type removeUserAttributeService struct {
	userRepo repo.UserRepository
	attrRepo repo.AttributeRepository
}

var _ RemoveUserAttributeService = (*removeUserAttributeService)(nil)

func NewRemoveUserAttributeService(
	userRepo repo.UserRepository,
	attrRepo repo.AttributeRepository,
) RemoveUserAttributeService {
	return &removeUserAttributeService{
		userRepo: userRepo,
		attrRepo: attrRepo,
	}
}

func (s *removeUserAttributeService) Execute(ctx context.Context, cmd RemoveUserAttributeCmd) error {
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

	u.RemoveAttribute(attribute.InternalID())

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update user", err)
	}

	return nil
}
