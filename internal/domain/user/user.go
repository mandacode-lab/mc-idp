package user

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type User struct {
	id        *UserInternalID
	subject   Subject
	poolID    pool.PoolInternalID
	providers map[provider.ProviderInternalID]*UserProvider
	createdAt time.Time
	updatedAt time.Time
}

func NewUser(
	id *UserInternalID,
	subject Subject,
	poolID pool.PoolInternalID,
	providers map[provider.ProviderInternalID]*UserProvider,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:        id,
		subject:   subject,
		poolID:    poolID,
		providers: providers,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getters
func (u *User) ID() *UserInternalID         { return u.id }
func (u *User) Subject() Subject            { return u.subject }
func (u *User) PoolID() pool.PoolInternalID { return u.poolID }
func (u *User) Providers() map[provider.ProviderInternalID]*UserProvider {
	return u.providers
}
func (u *User) CreatedAt() time.Time { return u.createdAt }
func (u *User) UpdatedAt() time.Time { return u.updatedAt }

type UserInternalID int64

func (i UserInternalID) Int64() int64 {
	return int64(i)
}

func NewUserInternalID(value int64) (UserInternalID, error) {
	if value <= 0 {
		return 0, errors.New("user internal ID must be positive")
	}
	return UserInternalID(value), nil
}

type Subject string

func (s Subject) String() string {
	return string(s)
}

func NewSubject(value string) (Subject, error) {
	if value == "" {
		return "", errors.New("subject cannot be empty")
	}
	return Subject(value), nil
}
