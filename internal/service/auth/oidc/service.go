package oidc

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/state"
)

type service struct {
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
