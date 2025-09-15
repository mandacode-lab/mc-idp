package user

import (
	"time"

	"github.com/google/uuid"
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type User struct {
	id         userval.ID
	serviceID  userval.ServiceID
	publicID   userval.PublicID
	providerID string
	provider   shared.Provider
	createdAt  time.Time
	updatedAt  time.Time
	events     []shared.DomainEvent
}

func NewUser(
	id userval.ID,
	serviceID userval.ServiceID,
	publicID userval.PublicID,
	providerID string,
	provider shared.Provider,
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
		events:     make([]shared.DomainEvent, 0),
	}
}

func DraftUser(
	serviceID userval.ServiceID,
	providerID string,
	provider shared.Provider,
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

	u.raise(NewUserCreatedEvent(u.publicID.String(), string(provider), providerID))
	return u
}

// Getter methods

func (u *User) ID() userval.ID {
	return u.id
}

func (u *User) ServiceID() userval.ServiceID {
	return u.serviceID
}

func (u *User) PublicID() userval.PublicID {
	return u.publicID
}

func (u *User) ProviderID() string {
	return u.providerID
}

func (u *User) Provider() shared.Provider {
	return u.provider
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

func (u *User) UpdatedAt() time.Time {
	return u.updatedAt
}

// Event methods

func (u *User) raise(e shared.DomainEvent) {
	u.events = append(u.events, e)
}

func (u *User) PullEvents() []shared.DomainEvent {
	events := u.events
	u.events = nil
	return events
}