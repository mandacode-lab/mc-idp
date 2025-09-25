package user

import (
	"time"

	"github.com/google/uuid"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type User struct {
	id         userval.ID
	serviceID  sharedval.ServiceID
	publicID   userval.PublicID
	providerID userval.ProviderID
	provider   sharedval.Provider
	createdAt  time.Time
	updatedAt  time.Time
}

func NewUser(
	id userval.ID,
	serviceID sharedval.ServiceID,
	publicID userval.PublicID,
	providerID userval.ProviderID,
	provider sharedval.Provider,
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
	serviceID sharedval.ServiceID,
	providerID userval.ProviderID,
	provider sharedval.Provider,
) *User {
	now := time.Now().UTC()
	id := userval.NewID(0) // ID will be set by the database
	publicID := userval.NewPublicID(uuid.New())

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

func (u *User) ID() userval.ID {
	return u.id
}

func (u *User) ServiceID() sharedval.ServiceID {
	return u.serviceID
}

func (u *User) PublicID() userval.PublicID {
	return u.publicID
}

func (u *User) ProviderID() userval.ProviderID {
	return u.providerID
}

func (u *User) Provider() sharedval.Provider {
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
func (u *User) UpdateProviderID(providerID userval.ProviderID) {
	u.providerID = providerID
	u.updatedAt = time.Now().UTC()
}

