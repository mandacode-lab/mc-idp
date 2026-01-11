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

type RedirectURL string

func NewRedirectURL(url string) RedirectURL {
	return RedirectURL(url)
}

type Scope string

func NewScope(scope string) Scope {
	return Scope(scope)
}

type AttributeMapping struct {
	Key   string
	Value string
}
