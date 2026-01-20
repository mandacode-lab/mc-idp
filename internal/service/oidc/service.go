package oidc

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// TODO: implement OIDCProviderService

var _ service.OIDCProviderService = (*Service)(nil)

type Service struct {
}

// CreateOIDCProvider implements [service.OIDCProviderService].
func (s *Service) CreateOIDCProvider(ctx context.Context, input service.CreateOIDCProviderCmd) (*service.CreateOIDCProviderResult, error) {
	panic("unimplemented")
}

// DeleteOIDCProvider implements [service.OIDCProviderService].
func (s *Service) DeleteOIDCProvider(ctx context.Context, input service.DeleteOIDCProviderCmd) error {
	panic("unimplemented")
}

// GetOIDCProvider implements [service.OIDCProviderService].
func (s *Service) GetOIDCProvider(ctx context.Context, input service.GetOIDCProviderCmd) (*service.GetOIDCProviderResult, error) {
	panic("unimplemented")
}

// UpdateOIDCProvider implements [service.OIDCProviderService].
func (s *Service) UpdateOIDCProvider(ctx context.Context, input service.UpdateOIDCProviderCmd) error {
	panic("unimplemented")
}

func NewService() *Service {
	return &Service{}
}
