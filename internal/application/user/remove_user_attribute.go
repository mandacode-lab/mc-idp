package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RemoveUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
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
		return err
	}

	if u == nil {
		return err
	}

	u.RemoveAttribute(cmd.AttributeID)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return err
	}

	return nil
}
