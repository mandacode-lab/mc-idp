package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/user"
)

var (
	DefaultTestUserInternalID user.UserInternalID
	DefaultTestSubject        user.Subject
)

func init() {
	var err error
	DefaultTestUserInternalID, err = user.NewUserInternalID(123)
	if err != nil {
		panic(err)
	}
	DefaultTestSubject, err = user.NewSubject("test-subject-123")
	if err != nil {
		panic(err)
	}
}

type UserOption func(*userBuilder)

type userBuilder struct {
	id        *user.UserInternalID
	subject   user.Subject
	poolID    pool.PoolInternalID
	providers map[provider.ProviderInternalID]*user.UserProvider
	createdAt time.Time
	updatedAt time.Time
}

func User(opts ...UserOption) *user.User {
	builder := &userBuilder{
		id:        &DefaultTestUserInternalID,
		subject:   DefaultTestSubject,
		poolID:    DefaultTestPoolInternalID,
		providers: make(map[provider.ProviderInternalID]*user.UserProvider),
		createdAt: fixedTime,
		updatedAt: fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return user.NewUser(
		builder.id,
		builder.subject,
		builder.poolID,
		builder.providers,
		builder.createdAt,
		builder.updatedAt,
	)
}

// User Options

func WithUserInternalID(id user.UserInternalID) UserOption {
	return func(b *userBuilder) {
		b.id = &id
	}
}

func WithNoUserInternalID() UserOption {
	return func(b *userBuilder) {
		b.id = nil
	}
}

func WithUserSubject(subject user.Subject) UserOption {
	return func(b *userBuilder) {
		b.subject = subject
	}
}

func WithUserPoolID(poolID pool.PoolInternalID) UserOption {
	return func(b *userBuilder) {
		b.poolID = poolID
	}
}

func WithUserProviders(providers map[provider.ProviderInternalID]*user.UserProvider) UserOption {
	return func(b *userBuilder) {
		b.providers = providers
	}
}

func WithUserProvider(providerID provider.ProviderInternalID, providerUID user.ProviderUID) UserOption {
	return func(b *userBuilder) {
		if b.providers == nil {
			b.providers = make(map[provider.ProviderInternalID]*user.UserProvider)
		}
		b.providers[providerID] = user.NewUserProvider(providerID, providerUID, fixedTime)
	}
}

func WithUserCreatedAt(createdAt time.Time) UserOption {
	return func(b *userBuilder) {
		b.createdAt = createdAt
	}
}

func WithUserUpdatedAt(updatedAt time.Time) UserOption {
	return func(b *userBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithUserTimestamps(createdAt, updatedAt time.Time) UserOption {
	return func(b *userBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}

// UserProvider creates a test UserProvider
func UserProvider(providerID provider.ProviderInternalID, providerUID user.ProviderUID) *user.UserProvider {
	return user.NewUserProvider(providerID, providerUID, fixedTime)
}
