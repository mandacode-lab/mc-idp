package client

type InternalID string

func NewInternalID(id string) InternalID {
	return InternalID(id)
}

type ClientID string

func NewClientID(id string) ClientID {
	return ClientID(id)
}

type ClientName string

func NewClientName(name string) ClientName {
	return ClientName(name)
}

type ClientSecret string

func NewClientSecret(secret string) ClientSecret {
	return ClientSecret(secret)
}
