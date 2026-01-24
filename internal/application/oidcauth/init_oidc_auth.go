package oidcauth

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/auth"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type InitOIDCAuthCmd struct {
	ClientID     client.ClientID
	PoolID       pool.PoolID
	ProviderID   provider.ProviderID
	CodeVerifier *string
	RedirectURI  provider.RedirectURI
}

type InitOIDCAuthResult struct {
	State string
	Nonce string
}

type InitOIDCAuthService interface {
	Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error)
}

type initOIDCAuthService struct {
	poolProviderRepo repo.PoolProviderRepository
	poolRepo         repo.PoolRepository
	providerRepo     repo.ProviderRepository
	authStore        auth.AuthTransactionStore
	randGen          rand.Generator
}

func NewInitOIDCAuthService(
	poolProviderRepo repo.PoolProviderRepository,
	poolRepo repo.PoolRepository,
	providerRepo repo.ProviderRepository,
	authStore auth.AuthTransactionStore,
	randGen rand.Generator,
) InitOIDCAuthService {
	return &initOIDCAuthService{
		poolProviderRepo: poolProviderRepo,
		poolRepo:         poolRepo,
		providerRepo:     providerRepo,
		authStore:        authStore,
		randGen:          randGen,
	}
}

var _ InitOIDCAuthService = (*initOIDCAuthService)(nil)

func (s *initOIDCAuthService) Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error) {
	// Convert public IDs to internal IDs
	pl, err := s.poolRepo.FindByPoolID(ctx, cmd.PoolID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find pool", err)
	}
	if pl == nil {
		return nil, merr.New(merr.ErrNotFound, "pool not found", nil)
	}

	prov, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}
	if prov == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	poolProvider, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, pl.InternalID(), prov.InternalID())
	if err != nil {
		return nil, err
	}

	if poolProvider == nil {
		return nil, merr.New(merr.ErrNotFound, "pool provider not found", nil)
	}

	if !poolProvider.Enabled() {
		return nil, merr.New(merr.ErrBadRequest, "pool provider is disabled", nil)
	}

	state, err := s.randGen.GenerateRandomString(32)
	if err != nil {
		return nil, err
	}

	nonce, err := s.randGen.GenerateRandomString(32)
	if err != nil {
		return nil, err
	}

	tx := &auth.AuthTransaction{
		PoolID:       cmd.PoolID,
		ProviderID:   cmd.ProviderID,
		ClientID:     cmd.ClientID,
		State:        state,
		Nonce:        nonce,
		RedirectURI:  cmd.RedirectURI,
		CodeVerifier: cmd.CodeVerifier,
	}

	if err := s.authStore.Save(ctx, tx); err != nil {
		return nil, err
	}

	return &InitOIDCAuthResult{
		State: state,
		Nonce: nonce,
	}, nil
}
