package user

type ProviderUID string

func NewProviderUID(uid string) ProviderUID {
	return ProviderUID(uid)
}

func (p ProviderUID) String() string {
	return string(p)
}
