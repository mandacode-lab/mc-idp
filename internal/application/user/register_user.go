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
	Attributes  map[attr.AttributeInternalID]user.UserAttribute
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
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
	txManager        repo.TxManager
	randGen          rand.Generator
}

func NewRegisterUserService(
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	txManager repo.TxManager,
	randGen rand.Generator,
) RegisterUserService {
	return &registerUserService{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
		txManager:        txManager,
		randGen:          randGen,
	}
}

var _ RegisterUserService = (*registerUserService)(nil)

func (s *registerUserService) Execute(ctx context.Context, cmd RegisterUserCmd) (*RegisterUserResult, error) {
	// Find pool and provider by public IDs to get internal IDs
	poolEntity, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if poolEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	providerEntity, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if providerEntity == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	// Generate UserID
	userIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate user ID", err)
	}
	userID, err := user.NewUserInternalID(userIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create user ID", err)
	}

	// Generate Subject (auto-generated)
	subjectStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate subject", err)
	}
	subject, err := user.NewSubject(subjectStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create subject", err)
	}

	// Create new user with attributes from cmd
	now := time.Now()
	newUser := user.NewUser(
		userID,
		subject,
		poolEntity.InternalID(),
		[]user.Role{},  // empty roles
		cmd.Attributes, // attributes from command
		now,
		now,
	)

	// Create UserProvider linking user to provider
	newUserProvider := userprovider.NewUserProvider(
		userID,
		providerEntity.InternalID(),
		cmd.ProviderUID,
		now,
	)

	// Execute in transaction
	var createdUser *user.User
	err = s.txManager.WithTx(ctx, func(tx repo.Tx) error {
		// Create user
		if err := s.userRepo.CreateTx(ctx, tx, newUser); err != nil {
			return merr.New(merr.ErrInternalServerError, "failed to create user", err)
		}

		// Create user provider
		if err := s.userProviderRepo.CreateTx(ctx, tx, newUserProvider); err != nil {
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
