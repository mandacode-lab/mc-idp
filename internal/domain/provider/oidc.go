package provider

import (
	"errors"
)

type OIDCProvider struct {
	issuerURL    IssuerURL
	clientID     ClientID
	clientSecret EncryptedClientSecret
	redirectURI  RedirectURI
	scopes       []Scope
	providerID   ProviderID
}

func NewOIDCProvider(
	issuerURL IssuerURL,
	clientID ClientID,
	clientSecret EncryptedClientSecret,
	redirectURI RedirectURI,
	scopes []Scope,
	providerID ProviderID,
) OIDCProvider {
	return OIDCProvider{
		issuerURL:    issuerURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURI:  redirectURI,
		scopes:       scopes,
		providerID:   providerID,
	}
}

func (o OIDCProvider) IssuerURL() IssuerURL                { return o.issuerURL }
func (o OIDCProvider) ClientID() ClientID                  { return o.clientID }
func (o OIDCProvider) ClientSecret() EncryptedClientSecret { return o.clientSecret }
func (o OIDCProvider) RedirectURI() RedirectURI            { return o.redirectURI }
func (o OIDCProvider) Scopes() []Scope                     { return o.scopes }
func (o OIDCProvider) ProviderID() ProviderID              { return o.providerID }

type IssuerURL string

func (i IssuerURL) String() string {
	return string(i)
}

func NewIssuerURL(value string) (IssuerURL, error) {
	if value == "" {
		return "", errors.New("issuer URL cannot be empty")
	}
	return IssuerURL(value), nil
}

type ClientID string

func (c ClientID) String() string {
	return string(c)
}

func NewClientID(value string) (ClientID, error) {
	if value == "" {
		return "", errors.New("client ID cannot be empty")
	}
	return ClientID(value), nil
}

type EncryptedClientSecret []byte

func (e EncryptedClientSecret) Bytes() []byte {
	return []byte(e)
}

func NewEncryptedClientSecret(value []byte) (EncryptedClientSecret, error) {
	if len(value) == 0 {
		return nil, errors.New("encrypted client secret cannot be empty")
	}
	return EncryptedClientSecret(value), nil
}

type RedirectURI string

func (r RedirectURI) String() string {
	return string(r)
}

func NewRedirectURI(value string) (RedirectURI, error) {
	if value == "" {
		return "", errors.New("redirect URI cannot be empty")
	}
	return RedirectURI(value), nil
}

type Scope string

func (s Scope) String() string {
	return string(s)
}

func NewScope(value string) (Scope, error) {
	if value == "" {
		return "", errors.New("scope cannot be empty")
	}
	return Scope(value), nil
}
