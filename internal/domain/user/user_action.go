package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/ssam"
)

func (u *User) UpdateServiceID(serviceID ssam.ServiceID) {
	u.serviceID = serviceID
	u.updatedAt = time.Now()
}

func (u *User) UpdateProvider(provider provider.Provider) {
	u.provider = provider
	u.updatedAt = time.Now()
}

func (u *User) UpdateProviderID(providerID provider.ProviderUserID) {
	u.providerID = providerID
	u.updatedAt = time.Now()
}

func (u *User) SetUserInfo(info *UserInfo) {
	u.info = info
}
