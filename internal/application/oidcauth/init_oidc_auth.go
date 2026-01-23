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
	poolProviderRepo repo.PoolProviderRepository
	authStore        auth.AuthTransactionStore
	randGen          rand.Generator
}

func NewInitOIDCAuthService(
	poolProviderRepo repo.PoolProviderRepository,
	authStore auth.AuthTransactionStore,
	randGen rand.Generator,
) InitOIDCAuthService {
	return &initOIDCAuthService{
		poolProviderRepo: poolProviderRepo,
		authStore:        authStore,
		randGen:          randGen,
	}
}

var _ InitOIDCAuthService = (*initOIDCAuthService)(nil)

func (s *initOIDCAuthService) Execute(ctx context.Context, cmd InitOIDCAuthCmd) (*InitOIDCAuthResult, error) {
	poolProvider, err := s.poolProviderRepo.FindByPoolAndProvider(ctx, cmd.PoolID, cmd.ProviderID)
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
