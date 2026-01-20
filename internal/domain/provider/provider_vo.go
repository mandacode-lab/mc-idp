package provider

type ProviderID string

func (p ProviderID) String() string {
	return string(p)
}

type ProviderName string

type AuthProviderType string

const (
	// AuthProviderTypeUserpass AuthProviderType = "USERPASS"
	AuthProviderTypeOIDC AuthProviderType = "OIDC"
)
