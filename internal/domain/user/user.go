package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/ssam"
)

type User struct {
	id         UserID
	serviceID  ssam.ServiceID
	provider   provider.Provider
	providerID provider.ProviderUserID
	info       *UserInfo
	createdAt  time.Time
	updatedAt  time.Time
}

func NewUser(
	id UserID,
	serviceID ssam.ServiceID,
	providerID provider.ProviderUserID,
	provider provider.Provider,
	info *UserInfo,
	createdAt time.Time,
	updatedAt time.Time,
) *User {
	return &User{
		id:         id,
		serviceID:  serviceID,
		providerID: providerID,
		provider:   provider,
		info:       info,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (u *User) ID() UserID                          { return u.id }
func (u *User) ServiceID() ssam.ServiceID           { return u.serviceID }
func (u *User) ProviderID() provider.ProviderUserID { return u.providerID }
func (u *User) Provider() provider.Provider         { return u.provider }
func (u *User) Info() *UserInfo                     { return u.info }
func (u *User) CreatedAt() time.Time                { return u.createdAt }
func (u *User) UpdatedAt() time.Time                { return u.updatedAt }
