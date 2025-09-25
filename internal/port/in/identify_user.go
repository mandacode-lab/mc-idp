package in

import (
	"context"

	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
)

type UserIdentityResult struct {
	UserInfo
	RawData map[string]any
}

type IdentifyByCodeRequest struct {
	Provider        sharedval.Provider
	OAuthCode       string
	State           string
	ClientAppID     sharedval.SSAMClientID
	ClientAppSecret []byte
}

type IdentifyByTokenRequest struct {
	Provider        sharedval.Provider
	Token           string
	ClientAppID     sharedval.SSAMClientID
	ClientAppSecret []byte
}

type GetAuthURLRequest struct {
	Provider        sharedval.Provider
	ClientAppID     sharedval.SSAMClientID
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
