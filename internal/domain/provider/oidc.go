package provider

type IssuerURL string

func (i IssuerURL) String() string {
	return string(i)
}

type ClientID string

func (c ClientID) String() string {
	return string(c)
}

type EncryptedClientSecret string

func (e EncryptedClientSecret) String() string {
	return string(e)
}

type RedirectURI string

func (r RedirectURI) String() string {
	return string(r)
}

type Scope string

func (s Scope) String() string {
	return string(s)
}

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
