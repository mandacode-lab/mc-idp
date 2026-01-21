package user

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RegisterUserCmd struct {
	Subject user.Subject
	PoolID  pool.PoolID
}

type RegisterUserResult struct {
	UserID user.UserID
}

type RegisterUserService interface {
	Execute(ctx context.Context, cmd RegisterUserCmd) (*RegisterUserResult, error)
}

type registerUserService struct {
	userRepo repo.UserRepository
	randGen  rand.Generator
}

func NewRegisterUserService(userRepo repo.UserRepository, randGen rand.Generator) RegisterUserService {
	return &registerUserService{
		userRepo: userRepo,
		randGen:  randGen,
	}
}

var _ RegisterUserService = (*registerUserService)(nil)

func (s *registerUserService) Execute(ctx context.Context, cmd RegisterUserCmd) (*RegisterUserResult, error) {
	// Generate UserID
	userIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userID := user.UserID(userIDStr)

	// Create new user with empty roles and attributes
	now := time.Now()
	newUser := user.NewUser(
		userID,
		cmd.Subject,
		cmd.PoolID,
		[]user.Role{},                       // empty roles
		map[attr.AttributeID]user.UserAttribute{}, // empty attributes
		now,
		now,
	)

	if err := s.userRepo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	return &RegisterUserResult{
		UserID: userID,
	}, nil
}
