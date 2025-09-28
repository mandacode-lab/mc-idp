package entity

import (
	"time"

	"github.com/google/uuid"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type OAuthClient struct {
	id                   vo.OAuthClientID
	publicID             vo.OAuthClientPublicID
	ssamClientID         string
	provider             vo.Provider
	oauthClientID        string
	oauthSecretEncrypted string
	oauthSecretNonce     string
	encryptionKeyVersion string
	redirectURI          string
	scopes               []string
	createdAt            time.Time
	updatedAt            time.Time
}

func NewOAuthClient(
	id vo.OAuthClientID,
	publicID vo.OAuthClientPublicID,
	ssamClientID string,
	provider vo.Provider,
	oauthClientID string,
	oauthSecretEncrypted string,
	oauthSecretNonce string,
	encryptionKeyVersion string,
	redirectURI string,
	scopes []string,
	createdAt time.Time,
	updatedAt time.Time,
) *OAuthClient {
	return &OAuthClient{
		id:                   id,
		publicID:             publicID,
		ssamClientID:         ssamClientID,
		provider:             provider,
		oauthClientID:        oauthClientID,
		oauthSecretEncrypted: oauthSecretEncrypted,
		oauthSecretNonce:     oauthSecretNonce,
		encryptionKeyVersion: encryptionKeyVersion,
		redirectURI:          redirectURI,
		scopes:               scopes,
		createdAt:            createdAt,
		updatedAt:            updatedAt,
	}
}

func DraftOAuthClient(
	ssamClientID string,
	provider vo.Provider,
	oauthClientID string,
	oauthSecretEncrypted string,
	oauthSecretNonce string,
	encryptionKeyVersion string,
	redirectURI string,
	scopes []string,
) *OAuthClient {
	now := time.Now().UTC()
	id := vo.NewOAuthClientID(0)
	publicID := vo.NewOAuthClientPublicID(uuid.New())

	oc := NewOAuthClient(
		id,
		publicID,
		ssamClientID,
		provider,
		oauthClientID,
		oauthSecretEncrypted,
		oauthSecretNonce,
		encryptionKeyVersion,
		redirectURI,
		scopes,
		now,
		now,
	)

	return oc
}

// Getter methods

func (oc *OAuthClient) ID() vo.OAuthClientID {
	return oc.id
}

func (oc *OAuthClient) PublicID() vo.OAuthClientPublicID {
	return oc.publicID
}

func (oc *OAuthClient) SSAMClientID() string {
	return oc.ssamClientID
}

func (oc *OAuthClient) Provider() vo.Provider {
	return oc.provider
}

func (oc *OAuthClient) OAuthClientID() string {
	return oc.oauthClientID
}

func (oc *OAuthClient) OAuthSecretEncrypted() string {
	return oc.oauthSecretEncrypted
}

func (oc *OAuthClient) OAuthSecretNonce() string {
	return oc.oauthSecretNonce
}

func (oc *OAuthClient) EncryptionKeyVersion() string {
	return oc.encryptionKeyVersion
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

func (oc *OAuthClient) UpdateOAuthSecret(secretEncrypted, secretNonce, keyVersion string) {
	oc.oauthSecretEncrypted = secretEncrypted
	oc.oauthSecretNonce = secretNonce
	oc.encryptionKeyVersion = keyVersion
	oc.updatedAt = time.Now().UTC()
}

func (oc *OAuthClient) UpdateRedirectURI(redirectURI string) {
	oc.redirectURI = redirectURI
	oc.updatedAt = time.Now().UTC()
}

func (oc *OAuthClient) UpdateScopes(scopes []string) {
	oc.scopes = scopes
	oc.updatedAt = time.Now().UTC()
}
