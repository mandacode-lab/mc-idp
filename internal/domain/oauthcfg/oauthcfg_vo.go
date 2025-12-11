package oauthcfg

type OAuthConfigID string

func NewOAuthConfigID(id string) OAuthConfigID {
	return OAuthConfigID(id)
}

func (o OAuthConfigID) String() string {
	return string(o)
}

type ClientID string

func NewClientID(clientID string) ClientID {
	return ClientID(clientID)
}

func (c ClientID) String() string {
	return string(c)
}

type ClientSecret string

func NewClientSecret(secret string) ClientSecret {
	return ClientSecret(secret)
}

func (c ClientSecret) String() string {
	return string(c)
}
