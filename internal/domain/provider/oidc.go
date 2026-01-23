package provider

type IssuerURL string

type ClientID string

type EncryptedClientSecret string

type RedirectURI string

type Scope string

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
