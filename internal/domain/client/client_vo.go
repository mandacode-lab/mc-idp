package client

type ClientInternalID string

func (i ClientInternalID) String() string {
	return string(i)
}

type ClientID string

func (c ClientID) String() string {
	return string(c)
}

type ClientName string

func (c ClientName) String() string {
	return string(c)
}

type EncryptedSecret string

func (e EncryptedSecret) String() string {
	return string(e)
}
