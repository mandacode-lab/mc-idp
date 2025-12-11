package app

import (
	"context"
	"time"
)

type CreateOAuthConfigInput struct {
	SSAMClientID string
	Provider     string
	ClientID     string
	ClientSecret string
	RedirectURL  string
	Scopes       []string
}

type CreateOAuthConfigResult struct {
	OAuthConfigID string
}

type UpdateOAuthConfigInput struct {
	OAuthConfigID string
	ClientID      *string
	ClientSecret  *string
	RedirectURL   *string
	Scopes        *[]string
}

type OAuthConfigSecureView struct {
	OAuthConfigID string
	ServiceID     string
	SSAMClientID  string
	Provider      string
	ClientID      string
	RedirectURL   string
	Scopes        []string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type GetOAuthConfigInput struct {
	OAuthConfigID string
}

type ListOAuthConfigsInput struct {
	ServiceID *string
	Provider  *string
	Limit     int
	Offset    int
}

type DeleteOAuthConfigInput struct {
	OAuthConfigID string
}

type OAuthConfigManagement interface {
	Create(ctx context.Context, input CreateOAuthConfigInput) (CreateOAuthConfigResult, error)
	Update(ctx context.Context, input UpdateOAuthConfigInput) (OAuthConfigSecureView, error)
	Get(ctx context.Context, input GetOAuthConfigInput) (OAuthConfigSecureView, error)
	List(ctx context.Context, input ListOAuthConfigsInput) ([]OAuthConfigSecureView, error)
	Delete(ctx context.Context, input DeleteOAuthConfigInput) error
}
