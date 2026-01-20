package userprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type UserProvider struct {
	id          UserProviderID
	userID      user.UserID
	providerID  provider.ProviderID
	providerUID ProviderUID
	createdAt   time.Time
}

func NewUserProvider(
	id UserProviderID,
	userID user.UserID,
	providerID provider.ProviderID,
	providerUID ProviderUID,
	createdAt time.Time,
) *UserProvider {
	return &UserProvider{
		id:          id,
		userID:      userID,
		providerID:  providerID,
		providerUID: providerUID,
		createdAt:   createdAt,
	}
}

func (up *UserProvider) ID() UserProviderID              { return up.id }
func (up *UserProvider) UserID() user.UserID             { return up.userID }
func (up *UserProvider) ProviderID() provider.ProviderID { return up.providerID }
func (up *UserProvider) ProviderUID() ProviderUID        { return up.providerUID }
func (up *UserProvider) CreatedAt() time.Time            { return up.createdAt }
