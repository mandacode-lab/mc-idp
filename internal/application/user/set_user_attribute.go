package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type SetUserAttributeCmd struct {
	UserID      user.UserID
	AttributeID attr.AttributeID
	Value       user.AttributeValue
}

type SetUserAttributeService interface {
	Execute(ctx context.Context, cmd SetUserAttributeCmd) error
}

type setUserAttributeService struct {
	userRepo repo.UserRepository
}

var _ SetUserAttributeService = (*setUserAttributeService)(nil)

func NewSetUserAttributeService(userRepo repo.UserRepository) *setUserAttributeService {
	return &setUserAttributeService{
		userRepo: userRepo,
	}
}

func (s *setUserAttributeService) Execute(ctx context.Context, cmd SetUserAttributeCmd) error {
	u, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return err
	}

	if u == nil {
		return err
	}

	u.SetAttribute(cmd.AttributeID, cmd.Value)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return err
	}

	return nil
}
