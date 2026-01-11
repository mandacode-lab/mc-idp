package provider

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type service struct {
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
) UseCase {
	return &service{
		providerRepo:     providerRepo,
		providerAttrRepo: providerAttrRepo,
		attrRepo:         attrRepo,
		randGen:          randGen,
	}
}
