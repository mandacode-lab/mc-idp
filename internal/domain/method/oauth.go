package method

type OAuthMethod struct {
	provider     OAuthProvider
	clientID     OAuthClientID
	clientSecret OAuthClientSecret
	redirectURL  string
	scopes       []string
}

func NewOAuthMethod(
	provider OAuthProvider,
	clientID OAuthClientID,
	clientSecret OAuthClientSecret,
	redirectURL string,
	scopes []string,
) *OAuthMethod {
	return &OAuthMethod{
		provider:     provider,
		clientID:     clientID,
		clientSecret: clientSecret,
		redirectURL:  redirectURL,
		scopes:       scopes,
	}
}

// Getter methods
func (o *OAuthMethod) Provider() OAuthProvider         { return o.provider }
func (o *OAuthMethod) ClientID() OAuthClientID         { return o.clientID }
func (o *OAuthMethod) ClientSecret() OAuthClientSecret { return o.clientSecret }
func (o *OAuthMethod) RedirectURL() string             { return o.redirectURL }
func (o *OAuthMethod) Scopes() []string                { return o.scopes }
