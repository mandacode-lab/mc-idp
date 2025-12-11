package in

import (
	"time"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserInfo struct {
	UserID    vo.UserPublicID
	Nickname  string
	Email     string
	Provider  vo.Provider
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OAuthClient struct {
	ClientAppID   string
	Provider      vo.Provider
	OAuthClientID string
	RedirectURI   string
	Scopes        []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
