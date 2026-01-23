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
	randGen          rand.Generator
}

func NewUserRegistrationComponent(
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	randGen rand.Generator,
) *UserRegistrationComponent {
	return &UserRegistrationComponent{
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		randGen:          randGen,
	}
}

func (c *UserRegistrationComponent) Register(
	ctx context.Context,
	tx repo.Tx,
	poolID pool.PoolID,
	providerID provider.ProviderID,
	providerUID userprovider.ProviderUID,
	attrs map[attr.AttributeID]user.UserAttribute,
) (*user.User, error) {
	// Generate UserID
	userIDStr, err := c.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userID := user.UserID(userIDStr)

	// Generate Subject
	subjectStr, err := c.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	subject := user.Subject(subjectStr)

	// Generate User Provider ID
	userProviderIDStr, err := c.randGen.GenerateUUID()
	if err != nil {
		return nil, err
	}
	userProviderID := userprovider.UserProviderID(userProviderIDStr)

	// Create User
	now := time.Now()
	newUser := user.NewUser(
		userID,
		subject,
		poolID,
		[]user.Role{}, // empty roles
		attrs,         // attributes from command
		now,
		now,
	)

	// Create UserProvider
	newUserProvider := userprovider.NewUserProvider(
		userProviderID,
		userID,
		providerID,
		providerUID,
		now,
	)

	// Save User
	if err := c.userRepo.CreateWithTx(ctx, tx, newUser); err != nil {
		return nil, err
	}
	// Save UserProvider
	if err := c.userProviderRepo.CreateWithTx(ctx, tx, newUserProvider); err != nil {
		return nil, err
	}

	return newUser, nil
}
