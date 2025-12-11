package oauthcfg

import "time"

func (o *OAuthConfig) UpdateRedirectURI(newURI string) {
	o.redirectURI = newURI
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateScopes(newScopes []string) {
	o.scopes = newScopes
	o.updatedAt = time.Now()
}

func (o *OAuthConfig) UpdateClientSecret(newSecret ClientSecret) {
	o.clientSecret = newSecret
	o.updatedAt = time.Now()
}
