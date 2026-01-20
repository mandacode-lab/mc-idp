package oidc

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

type Service struct {
	oidcProviderRepo repo.OIDCProviderRepository
	providerRepo     repo.ProviderRepository
}

func NewService(
	oidcProviderRepo repo.OIDCProviderRepository,
	providerRepo repo.ProviderRepository,
) service.OIDCProviderService {
	return &Service{
		oidcProviderRepo: oidcProviderRepo,
		providerRepo:     providerRepo,
	}
}
