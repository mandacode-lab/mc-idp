package user

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/userprovider"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type UserRegistrationComponent struct {
	userRepo         repo.UserRepository
	userProviderRepo repo.UserProviderRepository
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
	randGen          rand.Generator
}

func NewUserRegistrationComponent(
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	randGen rand.Generator,
) *UserRegistrationComponent {
	return &UserRegistrationComponent{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
		randGen:          randGen,
	}
}

func (c *UserRegistrationComponent) Register(
	ctx context.Context,
	tx repo.Tx,
	poolID pool.PoolID,
	providerID provider.ProviderID,
	providerUID userprovider.ProviderUID,
	attrs map[attr.AttributeInternalID]user.UserAttribute,
) (*user.User, error) {
	// Find pool and provider by public IDs to get internal IDs
	poolEntity, err := c.poolRepo.FindByPoolID(ctx, poolID)
	if err != nil {
		return nil, err
	}
	if poolEntity == nil {
		return nil, err
	}

	providerEntity, err := c.providerRepo.FindByProviderID(ctx, providerID)
	if err != nil {
		return nil, err
	}
	if providerEntity == nil {
		return nil, err
	}

	// Generate UserID
	userIDStr, err := c.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userID, err := user.NewUserInternalID(userIDStr)
	if err != nil {
		return nil, err
	}

	// Generate Subject
	subjectStr, err := c.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	subject, err := user.NewSubject(subjectStr)
	if err != nil {
		return nil, err
	}

	// Create User
	now := time.Now()
	newUser := user.NewUser(
		userID,
		subject,
		poolEntity.InternalID(),
		[]user.Role{}, // empty roles
		attrs,         // attributes from command
		now,
		now,
	)

	// Create UserProvider
	newUserProvider := userprovider.NewUserProvider(
		userID,
		providerEntity.InternalID(),
		providerUID,
		now,
	)

	// Save User
	if err := c.userRepo.CreateTx(ctx, tx, newUser); err != nil {
		return nil, err
	}
	// Save UserProvider
	if err := c.userProviderRepo.CreateTx(ctx, tx, newUserProvider); err != nil {
		return nil, err
	}

	return newUser, nil
}
