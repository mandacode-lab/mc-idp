package in

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
)

type UserInfo struct {
	UserID    userval.PublicID
	Nickname  string
	Email     string
	Provider  shared.Provider
	CreatedAt time.Time
	UpdatedAt time.Time
}

type OAuthClient struct {
	ClientAppID   shared.ClientAppID
	Provider      shared.Provider
	OAuthClientID string
	RedirectURI   string
	Scopes        []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
