package oauthclient

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
)

type OAuthClient struct {
	id                oauthclientval.ID
	clientAppID       oauthclientval.ClientAppID
	provider          shared.Provider
	oauthClientID     string
	oauthSecretCt     []byte
	oauthSecretNonce  []byte
	dekWrapped        []byte
	dekNonce          []byte
	dekRotatedAt      time.Time
	redirectURI       string
	scopes            []string
	createdAt         time.Time
	updatedAt         time.Time
	events            []shared.DomainEvent
}

func NewOAuthClient(
	id oauthclientval.ID,
	clientAppID oauthclientval.ClientAppID,
	provider shared.Provider,
	oauthClientID string,
	oauthSecretCt []byte,
	oauthSecretNonce []byte,
	dekWrapped []byte,
	dekNonce []byte,
	dekRotatedAt time.Time,
	redirectURI string,
	scopes []string,
	createdAt time.Time,
	updatedAt time.Time,
) *OAuthClient {
	return &OAuthClient{
		id:                id,
		clientAppID:       clientAppID,
		provider:          provider,
		oauthClientID:     oauthClientID,
		oauthSecretCt:     oauthSecretCt,
		oauthSecretNonce:  oauthSecretNonce,
		dekWrapped:        dekWrapped,
		dekNonce:          dekNonce,
		dekRotatedAt:      dekRotatedAt,
		redirectURI:       redirectURI,
		scopes:            scopes,
		createdAt:         createdAt,
		updatedAt:         updatedAt,
		events:            make([]shared.DomainEvent, 0),
	}
}

func DraftOAuthClient(
	clientAppID oauthclientval.ClientAppID,
	provider shared.Provider,
	oauthClientID string,
	oauthSecretCt []byte,
	oauthSecretNonce []byte,
	dekWrapped []byte,
	dekNonce []byte,
	redirectURI string,
	scopes []string,
) *OAuthClient {
	now := time.Now().UTC()
	id := oauthclientval.NewID(0) // ID will be set by the database

	oc := NewOAuthClient(
		id,
		clientAppID,
		provider,
		oauthClientID,
		oauthSecretCt,
		oauthSecretNonce,
		dekWrapped,
		dekNonce,
		now,
		redirectURI,
		scopes,
		now,
		now,
	)

	oc.raise(NewOAuthClientCreatedEvent(oc.clientAppID.String(), string(provider)))
	return oc
}

// Getter methods

func (oc *OAuthClient) ID() oauthclientval.ID {
	return oc.id
}

func (oc *OAuthClient) ClientAppID() oauthclientval.ClientAppID {
	return oc.clientAppID
}

func (oc *OAuthClient) Provider() shared.Provider {
	return oc.provider
}

func (oc *OAuthClient) OAuthClientID() string {
	return oc.oauthClientID
}

func (oc *OAuthClient) OAuthSecretCt() []byte {
	return oc.oauthSecretCt
}

func (oc *OAuthClient) OAuthSecretNonce() []byte {
	return oc.oauthSecretNonce
}

func (oc *OAuthClient) DekWrapped() []byte {
	return oc.dekWrapped
}

func (oc *OAuthClient) DekNonce() []byte {
	return oc.dekNonce
}

func (oc *OAuthClient) DekRotatedAt() time.Time {
	return oc.dekRotatedAt
}

func (oc *OAuthClient) RedirectURI() string {
	return oc.redirectURI
}

func (oc *OAuthClient) Scopes() []string {
	return oc.scopes
}

func (oc *OAuthClient) CreatedAt() time.Time {
	return oc.createdAt
}

func (oc *OAuthClient) UpdatedAt() time.Time {
	return oc.updatedAt
}

// Update methods

func (oc *OAuthClient) UpdateOAuthSecret(secretCt, secretNonce []byte) {
	oc.oauthSecretCt = secretCt
	oc.oauthSecretNonce = secretNonce
	oc.updatedAt = time.Now().UTC()
	oc.raise(NewOAuthClientUpdatedEvent(oc.clientAppID.String(), "oauth_secret"))
}

func (oc *OAuthClient) RotateDek(dekWrapped, dekNonce []byte) {
	oc.dekWrapped = dekWrapped
	oc.dekNonce = dekNonce
	oc.dekRotatedAt = time.Now().UTC()
	oc.updatedAt = time.Now().UTC()
	oc.raise(NewOAuthClientUpdatedEvent(oc.clientAppID.String(), "dek_rotation"))
}

func (oc *OAuthClient) UpdateRedirectURI(redirectURI string) {
	oc.redirectURI = redirectURI
	oc.updatedAt = time.Now().UTC()
	oc.raise(NewOAuthClientUpdatedEvent(oc.clientAppID.String(), "redirect_uri"))
}

func (oc *OAuthClient) UpdateScopes(scopes []string) {
	oc.scopes = scopes
	oc.updatedAt = time.Now().UTC()
	oc.raise(NewOAuthClientUpdatedEvent(oc.clientAppID.String(), "scopes"))
}

// Event methods

func (oc *OAuthClient) raise(e shared.DomainEvent) {
	oc.events = append(oc.events, e)
}

func (oc *OAuthClient) PullEvents() []shared.DomainEvent {
	events := oc.events
	oc.events = nil
	return events
}