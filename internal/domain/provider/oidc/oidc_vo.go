package oidc

type ClientID string

func NewClientID(id string) ClientID {
	return ClientID(id)
}

type ClientSecret string

func NewClientSecret(secret string) ClientSecret {
	return ClientSecret(secret)
}

type IssuerURL string

func NewIssuerURL(url string) IssuerURL {
	return IssuerURL(url)
}

type RedirectURI string

func NewRedirectURI(url string) RedirectURI {
	return RedirectURI(url)
}

type Scope string

func NewScope(scope string) Scope {
	return Scope(scope)
}

type AttributeMapping struct {
	Key   string
	Value string
}
