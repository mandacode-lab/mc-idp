package ssam

type ServiceID string

func NewServiceID(id string) ServiceID {
	return ServiceID(id)
}

func (s ServiceID) String() string {
	return string(s)
}

type ClientID string

func NewClientID(id string) ClientID {
	return ClientID(id)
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
