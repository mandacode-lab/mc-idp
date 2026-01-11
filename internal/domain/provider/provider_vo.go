package provider

type ProviderID string

func NewProviderID(id string) ProviderID {
	return ProviderID(id)
}

func (p ProviderID) String() string {
	return string(p)
}

type ProviderName string

func NewProviderName(name string) ProviderName {
	return ProviderName(name)
}

type AuthProviderType string

const (
	// AuthProviderTypeUserpass AuthProviderType = "USERPASS"
	AuthProviderTypeOIDC AuthProviderType = "OIDC"
)
