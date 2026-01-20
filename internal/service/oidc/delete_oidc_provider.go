package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

// DeleteOIDCProvider implements [service.OIDCProviderService].
func (s *Service) DeleteOIDCProvider(ctx context.Context, input service.DeleteOIDCProviderCmd) error {
	if err := s.providerRepo.Delete(ctx, input.ProviderID); err != nil {
		return merr.New(merr.ErrInternalServerError, "failed to delete OIDC provider", err)
	}
	return nil
}
