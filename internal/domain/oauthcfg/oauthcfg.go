package oauthcfg

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/ssam"
)

type OAuthConfig struct {
	id           OAuthConfigID
	serviceID    ssam.ServiceID
	ssamClientID ssam.ClientID
	provider     provider.Provider
	clientID     ClientID
	clientSecret ClientSecret
	redirectURL  string
	scopes       []string
	createdAt    time.Time
	updatedAt    time.Time
}

func NewOAuthConfig(
	id OAuthConfigID,
	serviceID ssam.ServiceID,
	ssamClientID ssam.ClientID,
	provider provider.Provider,
	clientID ClientID,
	clientSecret ClientSecret,
	redirectURL string,
	scopes []string,
	createdAt time.Time,
	updatedAt time.Time,
) *OAuthConfig {
	return &OAuthConfig{
		id:           id,
		serviceID:    serviceID,
		ssamClientID: ssamClientID,
		provider:     provider,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		scopes:       scopes,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}

// Getter methods
func (o *OAuthConfig) ID() OAuthConfigID           { return o.id }
func (o *OAuthConfig) ServiceID() ssam.ServiceID   { return o.serviceID }
func (o *OAuthConfig) SSAMClientID() ssam.ClientID { return o.ssamClientID }
func (o *OAuthConfig) Provider() provider.Provider { return o.provider }
func (o *OAuthConfig) ClientID() ClientID          { return o.clientID }
func (o *OAuthConfig) ClientSecret() ClientSecret  { return o.clientSecret }
func (o *OAuthConfig) RedirectURL() string         { return o.redirectURL }
func (o *OAuthConfig) Scopes() []string            { return o.scopes }
func (o *OAuthConfig) CreatedAt() time.Time        { return o.createdAt }
func (o *OAuthConfig) UpdatedAt() time.Time        { return o.updatedAt }
