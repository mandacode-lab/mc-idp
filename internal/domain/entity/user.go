package entity

import (
	"time"

	"github.com/google/uuid"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type User struct {
	id         vo.UserID
	publicID   vo.UserPublicID
	serviceID  string
	provider   vo.Provider
	providerID string
	createdAt  time.Time
	updatedAt  time.Time
}

func NewUser(
	id vo.UserID,
	serviceID string,
	publicID vo.UserPublicID,
	providerID string,
	provider vo.Provider,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:         id,
		serviceID:  serviceID,
		publicID:   publicID,
		providerID: providerID,
		provider:   provider,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func DraftUser(
	serviceID string,
	providerID string,
	provider vo.Provider,
) *User {
	now := time.Now().UTC()
	id := vo.NewUserID(0) // ID will be set by the database
	publicID := vo.NewUserPublicID(uuid.New())

	u := NewUser(
		id,
		serviceID,
		publicID,
		providerID,
		provider,
		now,
		now,
	)

	return u
}

// Getter methods

func (u *User) ID() vo.UserID {
	return u.id
}

func (u *User) ServiceID() string {
	return u.serviceID
}

func (u *User) PublicID() vo.UserPublicID {
	return u.publicID
}

func (u *User) ProviderID() string {
	return u.providerID
}

func (u *User) Provider() vo.Provider {
	return u.provider
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// Equals checks if two users represent the same identity
func (u *User) Equals(other *User) bool {
	return u.serviceID == other.serviceID &&
		u.provider == other.provider &&
		u.providerID == other.providerID
}

// CanUpdate determines if user can be updated based on business rules
func (u *User) CanUpdate() bool {
	// Business rule: User must exist (have valid ID)
	return u.id.Value() > 0
}

// UpdateProviderID updates the user's provider ID and timestamp
func (u *User) UpdateProviderID(providerID string) {
	u.providerID = providerID
	u.updatedAt = time.Now().UTC()
}
