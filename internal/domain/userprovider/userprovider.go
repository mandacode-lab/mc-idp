package userprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type ProviderUID string

func (p ProviderUID) String() string {
	return string(p)
}

type UserProvider struct {
	userID      user.UserInternalID
	providerID  provider.ProviderInternalID
	providerUID ProviderUID
	createdAt   time.Time
}

func NewUserProvider(
	userID user.UserInternalID,
	providerID provider.ProviderInternalID,
	providerUID ProviderUID,
	createdAt time.Time,
) *UserProvider {
	return &UserProvider{
		userID:      userID,
		providerID:  providerID,
		providerUID: providerUID,
		createdAt:   createdAt,
	}
}

func (up *UserProvider) UserID() user.UserInternalID             { return up.userID }
func (up *UserProvider) ProviderID() provider.ProviderInternalID { return up.providerID }
func (up *UserProvider) ProviderUID() ProviderUID                { return up.providerUID }
func (up *UserProvider) CreatedAt() time.Time                    { return up.createdAt }
