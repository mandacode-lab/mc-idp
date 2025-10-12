package in

import (
	"context"

	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

type UserIdentityResult struct {
	UserInfo
	RawData map[string]any
}

type IdentifyByCodeRequest struct {
	Provider        vo.Provider
	OAuthCode       string
	State           string
	ClientAppID     string
	ClientAppSecret []byte
}

type IdentifyByTokenRequest struct {
	Provider        vo.Provider
	Token           string
	ClientAppID     string
	ClientAppSecret []byte
}

type IdentifyByIDTokenRequest struct {
	Provider        vo.Provider
	IDToken         string
	ClientAppID     string
	ClientAppSecret []byte
}

type GetAuthURLRequest struct {
	Provider        vo.Provider
	ClientAppID     string
	ClientAppSecret []byte
}

type GetAuthURLResult struct {
	AuthURL string
}

type IdentifyUserUsecase interface {
	IdentifyByCode(ctx context.Context, req *IdentifyByCodeRequest) (*UserIdentityResult, error)
	IdentifyByToken(ctx context.Context, req *IdentifyByTokenRequest) (*UserIdentityResult, error)
	IdentifyByIDToken(ctx context.Context, req *IdentifyByIDTokenRequest) (*UserIdentityResult, error)
	GetAuthURL(ctx context.Context, req *GetAuthURLRequest) (*GetAuthURLResult, error)
}
