package oauthclient

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

const (
	OAuthClientCreatedEventType = "oauthclient.created"
	OAuthClientUpdatedEventType = "oauthclient.updated"
	OAuthClientDeletedEventType = "oauthclient.deleted"
)

type OAuthClientCreatedEvent struct {
	shared.BaseEvent
	Provider string `json:"provider"`
}

func NewOAuthClientCreatedEvent(aggregateID, provider string) OAuthClientCreatedEvent {
	return OAuthClientCreatedEvent{
		BaseEvent: shared.NewBaseEvent(aggregateID, OAuthClientCreatedEventType),
		Provider:  provider,
	}
}

type OAuthClientUpdatedEvent struct {
	shared.BaseEvent
	UpdateType string `json:"update_type"`
}

func NewOAuthClientUpdatedEvent(aggregateID, updateType string) OAuthClientUpdatedEvent {
	return OAuthClientUpdatedEvent{
		BaseEvent:  shared.NewBaseEvent(aggregateID, OAuthClientUpdatedEventType),
		UpdateType: updateType,
	}
}

type OAuthClientDeletedEvent struct {
	shared.BaseEvent
}

func NewOAuthClientDeletedEvent(aggregateID string) OAuthClientDeletedEvent {
	return OAuthClientDeletedEvent{
		BaseEvent: shared.NewBaseEvent(aggregateID, OAuthClientDeletedEventType),
	}
}