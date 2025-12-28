package method

func (o *OAuthMethod) UpdateProvider(provider OAuthProvider) {
	o.provider = provider
}

func (o *OAuthMethod) UpdateClientID(clientID OAuthClientID) {
	o.clientID = clientID
}

func (o *OAuthMethod) UpdateRedirectURL(redirectURL string) {
	o.redirectURL = redirectURL
}

func (o *OAuthMethod) UpdateScopes(scopes []string) {
	o.scopes = scopes
}

func (o *OAuthMethod) UpdateClientSecret(newSecret OAuthClientSecret) {
	o.clientSecret = newSecret
}
