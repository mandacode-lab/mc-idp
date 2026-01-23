package userprovider

type ProviderUID string

func (p ProviderUID) String() string {
	return string(p)
}
