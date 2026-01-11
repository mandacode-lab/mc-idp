package provider

type ProviderAttributeName string

func NewProviderAttributeName(name string) ProviderAttributeName {
	return ProviderAttributeName(name)
}
