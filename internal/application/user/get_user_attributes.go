package user

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetUserAttributesCmd struct {
	UserID user.UserInternalID
}

type GetUserAttributesResult struct {
	UserAttributes map[string]UserAttributeView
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
		return nil, merr.New(merr.ErrInternalServerError, "failed to find user", err)
	}

	if u == nil {
		return nil, merr.New(merr.ErrNotFound, "user not found", nil)
	}

	attrs := make(map[string]UserAttributeView)
	for k, v := range u.GetAttributes() {
		attrs[string(k)] = UserAttributeView{
			AttributeID: string(v.AttributeID()),
			Value:       []byte(v.Value()),
			CreatedAt:   v.CreatedAt(),
			UpdatedAt:   v.UpdatedAt(),
		}
	}

	return &GetUserAttributesResult{
		UserAttributes: attrs,
	}, nil
}
