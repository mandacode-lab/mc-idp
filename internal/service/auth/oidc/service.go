package oidc

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/state"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

type Service struct {
	// Add service dependencies here
	stateManager     state.StateManager
	userRepo         repo.UserRepository
	userProviderRepo repo.UserProviderRepository
	userAttrRepo     repo.UserAttributeRepository
	oidcRepo         repo.OIDCProviderRepository
	oidcClient       oidc.OIDCClient
	attrMappingRepo  repo.ProviderAttributeMappingRepository
	randGen          rand.Generator
}

func NewService(
	stateManager state.StateManager,
	userRepo repo.UserRepository,
	userProviderRepo repo.UserProviderRepository,
	userAttrRepo repo.UserAttributeRepository,
	oidcRepo repo.OIDCProviderRepository,
	oidcClient oidc.OIDCClient,
	attrMappingRepo repo.ProviderAttributeMappingRepository,
	randGen rand.Generator,
) service.AuthService {
	return &Service{
		stateManager:     stateManager,
		userRepo:         userRepo,
		userProviderRepo: userProviderRepo,
		userAttrRepo:     userAttrRepo,
		oidcRepo:         oidcRepo,
		oidcClient:       oidcClient,
		attrMappingRepo:  attrMappingRepo,
		randGen:          randGen,
	}
}
