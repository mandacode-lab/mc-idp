package oauthclient

import (
	"time"

	"github.com/google/uuid"
	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type OAuthClient struct {
	id               oauthclientval.ID
	publicID         oauthclientval.PublicID
	ssamClientID     sharedval.SSAMClientID
	provider         sharedval.Provider
	oauthClientID    oauthclientval.OAuthClientID
	oauthSecretCt    []byte
	oauthSecretNonce []byte
	dekWrapped       []byte
	dekNonce         []byte
	dekRotatedAt     time.Time
	redirectURI      string
	scopes           []string
	createdAt        time.Time
	updatedAt        time.Time
}

func NewOAuthClient(
	id oauthclientval.ID,
	publicID oauthclientval.PublicID,
	ssamClientID sharedval.SSAMClientID,
	provider sharedval.Provider,
	oauthClientID oauthclientval.OAuthClientID,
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
		id:               id,
		publicID:         publicID,
		ssamClientID:     ssamClientID,
		provider:         provider,
		oauthClientID:    oauthClientID,
		oauthSecretCt:    oauthSecretCt,
		oauthSecretNonce: oauthSecretNonce,
		dekWrapped:       dekWrapped,
		dekNonce:         dekNonce,
		dekRotatedAt:     dekRotatedAt,
		redirectURI:      redirectURI,
		scopes:           scopes,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
	}
}

func DraftOAuthClient(
	ssamClientID sharedval.SSAMClientID,
	provider sharedval.Provider,
	oauthClientID oauthclientval.OAuthClientID,
	oauthSecretCt []byte,
	oauthSecretNonce []byte,
	dekWrapped []byte,
	dekNonce []byte,
	redirectURI string,
	scopes []string,
) *OAuthClient {
	now := time.Now().UTC()
	id := oauthclientval.NewID(0) // ID will be set by the database
	publicID := oauthclientval.NewPublicID(uuid.New())

	oc := NewOAuthClient(
		id,
		publicID,
		ssamClientID,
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

	return oc
}

// Getter methods

func (oc *OAuthClient) ID() oauthclientval.ID {
	return oc.id
}

func (oc *OAuthClient) PublicID() oauthclientval.PublicID {
	return oc.publicID
}

func (oc *OAuthClient) SSAMClientID() sharedval.SSAMClientID {
	return oc.ssamClientID
}

func (oc *OAuthClient) Provider() sharedval.Provider {
	return oc.provider
}

func (oc *OAuthClient) OAuthClientID() oauthclientval.OAuthClientID {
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
}

func (oc *OAuthClient) RotateDek(dekWrapped, dekNonce []byte) {
	oc.dekWrapped = dekWrapped
	oc.dekNonce = dekNonce
	oc.dekRotatedAt = time.Now().UTC()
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

