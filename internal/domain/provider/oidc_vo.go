package provider

type IssuerURL string

func (i IssuerURL) String() string {
	return string(i)
}

type ClientID string

func (c ClientID) String() string {
	return string(c)
}

type EncryptedClientSecret []byte

func (e EncryptedClientSecret) Bytes() []byte {
	return []byte(e)
}

type RedirectURI string

func (r RedirectURI) String() string {
	return string(r)
}

type Scope string

func (s Scope) String() string {
	return string(s)
}
