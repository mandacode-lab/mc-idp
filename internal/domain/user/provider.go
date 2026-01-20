package user

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type UserProvider struct {
	userID      UserID
	providerID  provider.ProviderID
	providerUID ProviderUID
	createdAt   time.Time
}

func NewUserProvider(
	userID UserID,
	providerID provider.ProviderID,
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

func (up *UserProvider) UserID() UserID                  { return up.userID }
func (up *UserProvider) ProviderID() provider.ProviderID { return up.providerID }
func (up *UserProvider) ProviderUID() ProviderUID        { return up.providerUID }
func (up *UserProvider) CreatedAt() time.Time            { return up.createdAt }
