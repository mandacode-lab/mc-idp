package oauthcfg

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type OAuthConfig struct {
	id           OAuthConfigID
	provider     provider.Provider
	clientID     ClientID
	clientSecret ClientSecret
	redirectURI  string
	scopes       []string
	createdAt    time.Time
	updatedAt    time.Time
}

func NewOAuthConfig(
	id OAuthConfigID,
	provider provider.Provider,
	clientID ClientID,
	clientSecret ClientSecret,
	redirectURI string,
	scopes []string,
	createdAt time.Time,
	updatedAt time.Time,
) *OAuthConfig {
	return &OAuthConfig{
		id:           id,
		provider:     provider,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       scopes,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}

// Getter methods
func (o *OAuthConfig) ID() OAuthConfigID           { return o.id }
func (o *OAuthConfig) Provider() provider.Provider { return o.provider }
func (o *OAuthConfig) ClientID() ClientID          { return o.clientID }
func (o *OAuthConfig) ClientSecret() ClientSecret  { return o.clientSecret }
func (o *OAuthConfig) RedirectURI() string         { return o.redirectURI }
func (o *OAuthConfig) Scopes() []string            { return o.scopes }
func (o *OAuthConfig) CreatedAt() time.Time        { return o.createdAt }
func (o *OAuthConfig) UpdatedAt() time.Time        { return o.updatedAt }
