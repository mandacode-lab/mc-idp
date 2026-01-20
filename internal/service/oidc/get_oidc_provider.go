package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// GetOIDCProvider implements [service.OIDCProviderService].
func (s *Service) GetOIDCProvider(ctx context.Context, input service.GetOIDCProviderCmd) (*service.GetOIDCProviderResult, error) {
	p, err := s.providerRepo.FindByID(ctx, input.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find OIDC provider", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	oidc := p.OIDC()
	if oidc == nil {
		return nil, merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	return &service.GetOIDCProviderResult{
		IssuerURL:   oidc.IssuerURL(),
		ClientID:    oidc.ClientID(),
		RedirectURI: oidc.RedirectURI(),
		Scopes:      oidc.Scopes(),
	}, nil
}
