package oidc

import "context"

type UseCase interface {
	CreateOIDCProvider(ctx context.Context, input CreateOIDCProviderInput) (*CreateOIDCProviderResult, error)
	GetOIDCProvider(ctx context.Context, input GetOIDCProviderInput) (*GetOIDCProviderResult, error)
	UpdateOIDCProvider(ctx context.Context, input UpdateOIDCProviderInput) (*UpdateOIDCProviderResult, error)
	DeleteOIDCProvider(ctx context.Context, input DeleteOIDCProviderInput) (*DeleteOIDCProviderResult, error)
}
