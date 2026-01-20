package user

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

func (s *Service) CreateUser(ctx context.Context, input service.CreateUserCmd) (*service.CreateUserResult, error) {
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

	return &service.CreateUserResult{
		UserID: userID.String(),
	}, nil
}
