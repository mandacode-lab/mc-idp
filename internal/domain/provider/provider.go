package provider

type Provider string

const (
	Google   Provider = "google"
	Facebook Provider = "facebook"
	Github   Provider = "github"
)

func NewProvider(provider string) Provider {
	return Provider(provider)
}

func (p Provider) String() string {
	return string(p)
}

func IsValid(p Provider) bool {
	switch p {
	case Google, Facebook, Github:
		return true
	default:
		return false
	}
}

type ProviderUserID string

func NewProviderUserID(id string) ProviderUserID {
	return ProviderUserID(id)
}

func (p ProviderUserID) String() string {
	return string(p)
}
