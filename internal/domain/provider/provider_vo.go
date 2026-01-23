package provider

type ProviderInternalID string

func (i ProviderInternalID) String() string {
	return string(i)
}

type ProviderID string

func (p ProviderID) String() string {
	return string(p)
}

type ProviderName string

func (p ProviderName) String() string {
	return string(p)
}

type AuthProviderType string

func (apt AuthProviderType) String() string {
	return string(apt)
}

const (
	// AuthProviderTypeUserpass AuthProviderType = "USERPASS"
	AuthProviderTypeOIDC AuthProviderType = "OIDC"
)

func (apt AuthProviderType) Values() []string {
	return []string{
		string(AuthProviderTypeOIDC),
	}
}
