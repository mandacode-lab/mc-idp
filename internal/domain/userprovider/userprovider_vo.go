package userprovider

type UserProviderID string

func (u UserProviderID) String() string {
	return string(u)
}

type ProviderUID string

func (p ProviderUID) String() string {
	return string(p)
}
