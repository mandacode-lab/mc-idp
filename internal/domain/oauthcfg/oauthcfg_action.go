package oauthcfg

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/ssam"
)

func (o *OAuthConfig) UpdateServiceID(serviceID ssam.ServiceID) {
	o.serviceID = serviceID
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateSSAMClientID(clientID ssam.ClientID) {
	o.ssamClientID = clientID
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateProvider(provider provider.Provider) {
	o.provider = provider
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateClientID(clientID ClientID) {
	o.clientID = clientID
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateRedirectURL(redirectURL string) {
	o.redirectURL = redirectURL
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateScopes(scopes []string) {
	o.scopes = scopes
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateClientSecret(newSecret ClientSecret) {
	o.clientSecret = newSecret
	o.updatedAt = time.Now()
}
