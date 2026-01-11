package user

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type CreateUserInput struct{}

type CreateUserResult struct {
	UserID string
}

func (s *service) CreateUser(ctx context.Context, input CreateUserInput) (*CreateUserResult, error) {
	now := time.Now()

	id, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userID := user.NewUserID(id)

	u := user.NewUser(
		userID,
		now,
		now,
	)

	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}

	return &CreateUserResult{
		UserID: userID.String(),
	}, nil
}
