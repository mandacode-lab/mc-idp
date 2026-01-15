package oidc

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/provider/oidc"
)

type IDTokenClaims struct {
	Issuer   string
	Subject  string
	Audience []string
	Expiry   time.Time
	IssuedAt time.Time
}

type VerifyCodeInput struct {
	Code     string
	Provider *oidc.OIDCProvider
}

type VerifyCodeResult struct {
	IDToken       string
	AccessToken   string
	IDTokenClaims *IDTokenClaims
}

type OIDCClient interface {
	VerifyCode(ctx context.Context, input *VerifyCodeInput) (*VerifyCodeResult, error)
}
