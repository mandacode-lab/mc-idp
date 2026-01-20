package login

import (
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
	"github.com/mandacode-com/mandacode-idp/internal/port/state"
	"github.com/mandacode-com/mandacode-idp/internal/service"
)

type Service struct {
	// Add service dependencies here
	randGen      rand.Generator
	poolRepo     repo.PoolRepository
	clientRepo   repo.ClientRepository
	providerRepo repo.ProviderRepository
	oidcRepo     repo.OIDCProviderRepository
	stateManager state.StateManager
}

func NewService(
	randGen rand.Generator,
	poolRepo repo.PoolRepository,
	clientRepo repo.ClientRepository,
	providerRepo repo.ProviderRepository,
	oidcRepo repo.OIDCProviderRepository,
	stateManager state.StateManager,
) service.LoginService {
	return &Service{
		randGen:      randGen,
		poolRepo:     poolRepo,
		clientRepo:   clientRepo,
		providerRepo: providerRepo,
		oidcRepo:     oidcRepo,
		stateManager: stateManager,
	}
}
