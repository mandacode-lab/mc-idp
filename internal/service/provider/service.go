package provider

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

var _ service.ProviderService = (*Service)(nil)

type Service struct {
	providerRepo     repo.ProviderRepository
	providerAttrRepo repo.ProviderAttributeMappingRepository
	attrRepo         repo.AttributeRepository
	randGen          rand.Generator
}

func NewService(
	providerRepo repo.ProviderRepository,
	providerAttrRepo repo.ProviderAttributeMappingRepository,
	attrRepo repo.AttributeRepository,
	randGen rand.Generator,
) service.ProviderService {
	return &Service{
		providerRepo:     providerRepo,
		providerAttrRepo: providerAttrRepo,
		attrRepo:         attrRepo,
		randGen:          randGen,
	}
}
