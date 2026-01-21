package user

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetUserAttributesCmd struct {
	UserID user.UserID
}

type GetUserAttributesResult struct {
	UserAttributes map[attr.AttributeID]user.UserAttribute
}

type GetUserAttributesService interface {
	Execute(ctx context.Context, cmd GetUserAttributesCmd) (*GetUserAttributesResult, error)
}

type getUserAttributesService struct {
	userRepo repo.UserRepository
}

var _ GetUserAttributesService = (*getUserAttributesService)(nil)

func NewGetUserAttributesService(userRepo repo.UserRepository) GetUserAttributesService {
	return &getUserAttributesService{
		userRepo: userRepo,
	}
}

func (s *getUserAttributesService) Execute(ctx context.Context, cmd GetUserAttributesCmd) (*GetUserAttributesResult, error) {
	u, err := s.userRepo.FindByID(ctx, cmd.UserID)
	if err != nil {
		return nil, err
	}

	if u == nil {
		return nil, err
	}

	return &GetUserAttributesResult{
		UserAttributes: u.GetAttributes(),
	}, nil
}
