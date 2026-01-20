package service

import (
	"context"
)

type VerifyCodeCmd struct {
	State string
	Code  string
}

type VerifyCodeResult struct {
	AccessToken  string
	RefreshToken string
}

type AuthService interface {
	VerifyCode(ctx context.Context, input VerifyCodeCmd) (*VerifyCodeResult, error)
}
