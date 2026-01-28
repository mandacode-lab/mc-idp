package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

func (u *User) AddUserProvider(up *UserProvider) {
	u.providers[up.ProviderID()] = up
	u.updatedAt = time.Now()
}

func (u *User) RemoveUserProvider(providerID provider.ProviderInternalID) {
	delete(u.providers, providerID)
	u.updatedAt = time.Now()
}

func (u *User) GetUserProvider(providerID provider.ProviderInternalID) (*UserProvider, bool) {
	up, exists := u.providers[providerID]
	return up, exists
}
