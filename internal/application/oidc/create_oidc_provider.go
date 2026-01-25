package oidc

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	providerapp "github.com/mandacode-com/mandacode-idp/internal/application/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type CreateOIDCProviderCmd struct {
	Name         provider.ProviderName
	IssuerURL    provider.IssuerURL
	ClientID     provider.ClientID
	ClientSecret provider.EncryptedClientSecret
	RedirectURI  provider.RedirectURI
	Scopes       []provider.Scope
}

type CreateOIDCProviderResult struct {
	Provider providerapp.ProviderView
}

type CreateOIDCProviderService interface {
	Execute(ctx context.Context, cmd CreateOIDCProviderCmd) (*CreateOIDCProviderResult, error)
}

type createOIDCProviderService struct {
	providerRepo repo.ProviderRepository
	randGen      rand.Generator
}

func NewCreateOIDCProviderService(providerRepo repo.ProviderRepository, randGen rand.Generator) CreateOIDCProviderService {
	return &createOIDCProviderService{
		providerRepo: providerRepo,
		randGen:      randGen,
	}
}

var _ CreateOIDCProviderService = (*createOIDCProviderService)(nil)

func (s *createOIDCProviderService) Execute(ctx context.Context, cmd CreateOIDCProviderCmd) (*CreateOIDCProviderResult, error) {
	// Generate InternalID using UUID
	internalIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate provider internal ID", err)
	}
	internalID, err := provider.NewProviderInternalID(internalIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create provider internal ID", err)
	}

	// Generate ProviderID
	providerIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to generate provider ID", err)
	}

	now := time.Now()
	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create provider ID", err)
	}

	oidcProvider := provider.NewOIDCProvider(
		cmd.IssuerURL,
		cmd.ClientID,
		cmd.ClientSecret,
		cmd.RedirectURI,
		cmd.Scopes,
		providerID,
	)

	newProvider := provider.NewProvider(
		internalID,
		providerID,
		cmd.Name,
		provider.AuthProviderTypeOIDC,
		true, // Enabled by default
		&oidcProvider,
		now,
		now,
	)

	if err := s.providerRepo.Create(ctx, newProvider); err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to create provider", err)
	}

	return &CreateOIDCProviderResult{
		Provider: providerapp.NewProviderFromDomain(newProvider),
	}, nil
}
