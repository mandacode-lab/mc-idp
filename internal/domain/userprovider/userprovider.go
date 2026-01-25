package userprovider

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type ProviderUID string

func (p ProviderUID) String() string {
	return string(p)
}

func NewProviderUID(value string) (ProviderUID, error) {
	if value == "" {
		return "", errors.New("provider UID cannot be empty")
	}
	return ProviderUID(value), nil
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
