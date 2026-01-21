package oidcauth

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type InitOIDCAuthCmd struct {
	ClientID     client.ClientID
	PoolID       pool.PoolID
	ProviderName provider.ProviderName
	CodeVerifier string
	RedirectURI  string
}

type InitOIDCAuthResult struct {
	State string
	Nonce string
}

type InitOIDCAuthService interface {
	Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
}

type initOIDCAuthService struct {
	clientRepo   repo.ClientRepository
	poolRepo     repo.PoolRepository
	providerRepo repo.ProviderRepository
	randGen      rand.Generator
}

func NewInitOIDCAuthService(
	clientRepo repo.ClientRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	randGen rand.Generator,
) InitOIDCAuthService {
	return &initOIDCAuthService{
		clientRepo:   clientRepo,
		poolRepo:     poolRepo,
		providerRepo: providerRepo,
		randGen:      randGen,
	}
}

var _ InitOIDCAuthService = (*initOIDCAuthService)(nil)

func (s *initOIDCAuthService) Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error) {
	// TODO: Implement OIDC auth initialization logic
	return &InitOIDCAuthResult{}, nil
}
