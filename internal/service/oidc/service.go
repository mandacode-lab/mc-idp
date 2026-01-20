package oidc

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.OIDCProviderService = (*Service)(nil)

type Service struct {
	providerRepo repo.ProviderRepository
	randGen      rand.Generator
}

func NewService(providerRepo repo.ProviderRepository, randGen rand.Generator) *Service {
	return &Service{
		providerRepo: providerRepo,
		randGen:      randGen,
	}
}
