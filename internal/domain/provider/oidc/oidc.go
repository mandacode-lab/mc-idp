package oidc

type OIDCProvider struct {
	issuerURL    IssuerURL
	clientID     ClientID
	clientSecret ClientSecret
	redirectURL  RedirectURL
	scopes       []Scope
}

func NewOIDCProvider(
	issuerURL IssuerURL,
	clientID ClientID,
	clientSecret ClientSecret,
	redirectURL RedirectURL,
	scopes []Scope,
) *OIDCProvider {
	return &OIDCProvider{
		issuerURL:    issuerURL,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		scopes:       scopes,
	}
}

// Getter methods
func (o *OIDCProvider) IssuerURL() IssuerURL       { return o.issuerURL }
func (o *OIDCProvider) ClientID() ClientID         { return o.clientID }
func (o *OIDCProvider) ClientSecret() ClientSecret { return o.clientSecret }
func (o *OIDCProvider) RedirectURL() RedirectURL   { return o.redirectURL }
func (o *OIDCProvider) Scopes() []Scope            { return o.scopes }
