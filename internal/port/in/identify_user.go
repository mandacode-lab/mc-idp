package in

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/shared"
)

type UserIdentityResult struct {
	UserInfo
	RawData map[string]any
}

type IdentifyByCodeRequest struct {
	Provider        shared.Provider
	OAuthCode       string
	State           string
	ClientAppID     shared.ClientAppID
	ClientAppSecret []byte
}

type IdentifyByTokenRequest struct {
	Provider        shared.Provider
	Token           string
	ClientAppID     shared.ClientAppID
	ClientAppSecret []byte
}

type GetAuthURLRequest struct {
	Provider        shared.Provider
	ClientAppID     shared.ClientAppID
	ClientAppSecret []byte
}

type GetAuthURLResult struct {
	AuthURL string
	State   string
}

type IdentifyUserUsecase interface {
	IdentifyByCode(ctx context.Context, req *IdentifyByCodeRequest) (*UserIdentityResult, error)
	IdentifyByToken(ctx context.Context, req *IdentifyByTokenRequest) (*UserIdentityResult, error)
	GetAuthURL(ctx context.Context, req *GetAuthURLRequest) (*GetAuthURLResult, error)
}

