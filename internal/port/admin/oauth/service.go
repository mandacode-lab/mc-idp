package oauth

import "context"

type ExchangeCodeResult struct {
	AccessToken  string
	RefreshToken *string
}

type UserInfo struct {
	Sub  string
	Name *string
}

type OAuthService interface {
	ExchangeCode(ctx context.Context, code string) (*ExchangeCodeResult, error)
	GetUserInfo(ctx context.Context, accessToken string) (*UserInfo, error)
}
