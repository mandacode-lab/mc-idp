package user

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

const (
	UserCreatedEventType = "user.created"
	UserUpdatedEventType = "user.updated"
	UserDeletedEventType = "user.deleted"
)

type UserCreatedEvent struct {
	shared.BaseEvent
	Provider   string `json:"provider"`
	ProviderID string `json:"provider_id"`
}

func NewUserCreatedEvent(aggregateID, provider, providerID string) UserCreatedEvent {
	return UserCreatedEvent{
		BaseEvent:  shared.NewBaseEvent(aggregateID, UserCreatedEventType),
		Provider:   provider,
		ProviderID: providerID,
	}
}

type UserUpdatedEvent struct {
	shared.BaseEvent
	UpdateType string `json:"update_type"`
}

func NewUserUpdatedEvent(aggregateID, updateType string) UserUpdatedEvent {
	return UserUpdatedEvent{
		BaseEvent:  shared.NewBaseEvent(aggregateID, UserUpdatedEventType),
		UpdateType: updateType,
	}
}

type UserDeletedEvent struct {
	shared.BaseEvent
}

func NewUserDeletedEvent(aggregateID string) UserDeletedEvent {
	return UserDeletedEvent{
		BaseEvent: shared.NewBaseEvent(aggregateID, UserDeletedEventType),
	}
}