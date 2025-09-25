package in

import (
	"time"

	oauthclientval "github.com/mandacode-com/mandacode-idp/internal/domain/oauthclient/value"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type UserInfo struct {
	UserID    userval.PublicID
	Nickname  string
	Email     string
	Provider  sharedval.Provider
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OAuthClient struct {
	ClientAppID   sharedval.SSAMClientID
	Provider      sharedval.Provider
	OAuthClientID oauthclientval.OAuthClientID
	RedirectURI   string
	Scopes        []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
