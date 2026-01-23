package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveUserAttributeCmd struct {
	UserID      user.UserInternalID
	AttributeID attr.AttributeInternalID
}

type RemoveUserAttributeService interface {
	Execute(ctx context.Context, cmd RemoveUserAttributeCmd) error
}

type removeUserAttributeService struct {
	userRepo repo.UserRepository
}

var _ RemoveUserAttributeService = (*removeUserAttributeService)(nil)

func NewRemoveUserAttributeService(userRepo repo.UserRepository) RemoveUserAttributeService {
	return &removeUserAttributeService{
		userRepo: userRepo,
	}
}

func (s *removeUserAttributeService) Execute(ctx context.Context, cmd RemoveUserAttributeCmd) error {
	u, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return merr.New(merr.ErrNotFound, "user not found", nil)
	}

	u.RemoveAttribute(cmd.AttributeID)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update user", err)
	}

	return nil
}
