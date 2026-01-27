package user

import (
	"context"
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/profile"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateUserInput struct {
	PoolID      pool.PoolID
	ProviderID  provider.ProviderID
	ProviderUID user.ProviderUID
}

type CreateUserResult struct {
	User    *user.User
	Profile *profile.Profile
}

type UserCreatorComponent interface {
	CreateUser(ctx context.Context, input *CreateUserInput) (*CreateUserResult, error)
	CreateUserTx(ctx context.Context, tx repo.Tx, input *CreateUserInput) (*CreateUserResult, error)
}

type userCreatorComponent struct {
	poolRepo     repo.PoolRepository
	providerRepo repo.ProviderRepository
	userRepo     repo.UserRepository
	profileRepo  repo.ProfileRepository
	txManager    repo.TxManager
	randGen      rand.Generator
}

// CreateUser implements [UserCreatorComponent].
func (u *userCreatorComponent) CreateUser(ctx context.Context, input *CreateUserInput) (*CreateUserResult, error) {
	var result *CreateUserResult
	err := u.txManager.WithTx(ctx, func(tx repo.Tx) error {
		var err error
		result, err = u.CreateUserTx(ctx, tx, input)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateUserTx implements [UserCreatorComponent].
func (u *userCreatorComponent) CreateUserTx(ctx context.Context, tx repo.Tx, input *CreateUserInput) (*CreateUserResult, error) {
	// Find Pool
	poolEntity, err := u.poolRepo.FindByPoolID(ctx, input.PoolID)
	if err != nil {
		return nil, err
	}
	if poolEntity == nil {
		return nil, errors.New("pool not found")
	}
	// Find Provider
	providerEntity, err := u.providerRepo.FindByProviderID(ctx, input.ProviderID)
	if err != nil {
		return nil, err
	}
	if providerEntity == nil {
		return nil, errors.New("provider not found")
	}

	now := time.Now()
	// Create the user
	subjectStr, err := u.randGen.GenerateULID()
	if err != nil {
		return nil, err
	}
	subject, err := user.NewSubject(subjectStr)
	if err != nil {
		return nil, err
	}
	newUser := user.NewUser(
		nil,
		subject,
		*poolEntity.ID(),
		[]user.Role{},
		map[provider.ProviderInternalID]*user.UserProvider{},
		now,
		now,
	)

	// Create user provider
	up := user.NewUserProvider(
		*providerEntity.ID(),
		input.ProviderUID,
		now,
	)
	newUser.AddUserProvider(up)

	// Create profile
	usernameStr := "user_" + subject.String()
	username, err := profile.NewUsername(usernameStr)
	if err != nil {
		return nil, err
	}
	nickname, err := profile.NewNickname(usernameStr)
	if err != nil {
		return nil, err
	}

	newProfile := profile.NewProfile(
		nil,
		*newUser.ID(),
		username,
		nil,
		false,
		&nickname,
		nil,
		nil,
		nil,
		now,
		now,
	)

	// Save user and profile
	createdUser, err := u.userRepo.CreateTx(ctx, tx, newUser)
	if err != nil {
		return nil, err
	}
	createdProfile, err := u.profileRepo.CreateTx(ctx, tx, newProfile)
	if err != nil {
		return nil, err
	}

	return &CreateUserResult{
		User:    createdUser,
		Profile: createdProfile,
	}, nil
}

func NewUserCreatorComponent(
	userRepo repo.UserRepository,
	profileRepo repo.ProfileRepository,
	randGen rand.Generator,
) UserCreatorComponent {
	return &userCreatorComponent{
		userRepo:    userRepo,
		profileRepo: profileRepo,
		randGen:     randGen,
	}
}
