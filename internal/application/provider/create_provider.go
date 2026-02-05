package provider

import (
	"context"
	"time"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/port/rand"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type CreateProviderCmd struct {
	Name         provider.ProviderName
	ProviderType provider.AuthProviderType
	Enabled      bool
	OIDC         *CreateOIDCProviderConfig
}

type CreateOIDCProviderConfig struct {
	IssuerURL    provider.IssuerURL
	ClientID     provider.ClientID
	ClientSecret provider.EncryptedClientSecret
	RedirectURI  provider.RedirectURI
	Scopes       []provider.Scope
}

type CreateProviderResult struct {
	Provider ProviderView
}

type CreateProviderService interface {
	Execute(ctx context.Context, cmd CreateProviderCmd) (*CreateProviderResult, error)
}

type createProviderService struct {
	providerRepo repo.ProviderRepository
	randGen      rand.Generator
}

func NewCreateProviderService(providerRepo repo.ProviderRepository, randGen rand.Generator) CreateProviderService {
	return &createProviderService{
		providerRepo: providerRepo,
		randGen:      randGen,
	}
}

func (s *createProviderService) Execute(ctx context.Context, cmd CreateProviderCmd) (*CreateProviderResult, error) {
	// If OIDC config provided, ensure type is OIDC
	if cmd.OIDC != nil && cmd.ProviderType != provider.AuthProviderTypeOIDC {
		return nil, merr.New(merr.ErrBadRequest, "OIDC config provided but provider type is not OIDC", nil)
	}

	// Generate ProviderID
	providerIDStr, err := s.randGen.GenerateUUID()
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to generate provider ID", err)
	}

	now := time.Now()
	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to create provider ID", err)
	}

	var oidcProvider *provider.OIDCProvider
	if cmd.OIDC != nil {
		o := provider.NewOIDCProvider(
			cmd.OIDC.IssuerURL,
			cmd.OIDC.ClientID,
			cmd.OIDC.ClientSecret,
			cmd.OIDC.RedirectURI,
			cmd.OIDC.Scopes,
			providerID,
		)
		oidcProvider = &o
	}

	newProvider := provider.NewProvider(
		nil,
		providerID,
		cmd.Name,
		cmd.ProviderType,
		cmd.Enabled,
		oidcProvider,
		now,
		now,
	)

	createdProvider, err := s.providerRepo.Create(ctx, newProvider)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to create provider", err)
	}

	return &CreateProviderResult{
		Provider: NewProviderFromDomain(createdProvider),
	}, nil
}
