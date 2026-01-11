package oidc

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type service struct {
	oidcProviderRepo repo.OIDCProviderRepository
	providerRepo     repo.ProviderRepository
}

func NewService(
	oidcProviderRepo repo.OIDCProviderRepository,
	providerRepo repo.ProviderRepository,
) UseCase {
	return &service{
		oidcProviderRepo: oidcProviderRepo,
		providerRepo:     providerRepo,
	}
}
