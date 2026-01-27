package user

import (
	"slices"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

func (u *User) AddRole(role Role) {
	u.roles = append(u.roles, role)
	u.updatedAt = time.Now()
}

func (u *User) RemoveRole(role Role) {
	for i, r := range u.roles {
		if r == role {
			u.roles = append(u.roles[:i], u.roles[i+1:]...)
			break
		}
	}
	u.updatedAt = time.Now()
}

func (u *User) HasRole(role Role) bool {
	return slices.Contains(u.roles, role)
}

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
