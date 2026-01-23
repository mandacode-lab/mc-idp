package user

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type RegisterUserCmd struct {
	PoolID      pool.PoolID
	ProviderID  provider.ProviderID
	ProviderUID userprovider.ProviderUID
	Attributes  map[attr.AttributeID]user.UserAttribute
}

type RegisterUserResult struct {
	User UserView
}

type RegisterUserService interface {
	Execute(ctx context.Context, cmd RegisterUserCmd) (*RegisterUserResult, error)
}

type registerUserService struct {
	userRepo         repo.UserRepository
	userProviderRepo repo.UserProviderRepository
	txManager        repo.TxManager
	randGen          rand.Generator
}

func NewRegisterUserService(
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	txManager repo.TxManager,
	randGen rand.Generator,
) RegisterUserService {
	return &registerUserService{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		txManager:        txManager,
		randGen:          randGen,
	}
}

var _ RegisterUserService = (*registerUserService)(nil)

func (s *registerUserService) Execute(ctx context.Context, cmd RegisterUserCmd) (*RegisterUserResult, error) {
	// Generate UserID
	userIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate user ID", err)
	}
	userID := user.UserID(userIDStr)

	// Generate Subject (auto-generated)
	subjectStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate subject", err)
	}
	subject := user.Subject(subjectStr)

	// Generate UserProviderID
	userProviderIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate user provider ID", err)
	}
	userProviderID := userprovider.UserProviderID(userProviderIDStr)

	// Create new user with attributes from cmd
	now := time.Now()
	newUser := user.NewUser(
		userID,
		subject,
		cmd.PoolID,
		[]user.Role{},  // empty roles
		cmd.Attributes, // attributes from command
		now,
		now,
	)

	// Create UserProvider linking user to provider
	newUserProvider := userprovider.NewUserProvider(
		userProviderID,
		userID,
		cmd.ProviderID,
		cmd.ProviderUID,
		now,
	)

	// Execute in transaction
	var createdUser *user.User
	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		// Create user
		if err := s.userRepo.CreateWithTx(ctx, tx, newUser); err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to create user", err)
		}

		// Create user provider
		if err := s.userProviderRepo.CreateWithTx(ctx, tx, newUserProvider); err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to create user provider", err)
		}

		createdUser = newUser
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &RegisterUserResult{
		User: NewUserFromDomain(createdUser),
	}, nil
}
