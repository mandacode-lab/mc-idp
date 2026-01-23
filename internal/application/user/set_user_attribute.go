package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type SetUserAttributeCmd struct {
	UserID      user.UserInternalID
	AttributeID attr.AttributeInternalID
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
		return merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return merr.New(merr.ErrNotFound, "user not found", nil)
	}

	u.SetAttribute(cmd.AttributeID, cmd.Value)

	if err := s.userRepo.Update(ctx, u); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to update user", err)
	}

	return nil
}
