package provider

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
	"github.com/mandacode-lab/mc-idp/internal/port/repo"
)

type UpdateProviderCmd struct {
	ProviderID provider.ProviderID
	Name       *provider.ProviderName
	Enabled    *bool
	OIDC       *UpdateOIDCProviderConfig
}

type UpdateOIDCProviderConfig struct {
	IssuerURL    *provider.IssuerURL
	ClientID     *provider.ClientID
	ClientSecret *provider.EncryptedClientSecret
	RedirectURI  *provider.RedirectURI
	Scopes       []provider.Scope
}

type UpdateProviderResult struct {
	Provider ProviderView
}

type UpdateProviderService interface {
	Execute(ctx context.Context, cmd UpdateProviderCmd) (*UpdateProviderResult, error)
}

type updateProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewUpdateProviderService(providerRepo repo.ProviderRepository) UpdateProviderService {
	return &updateProviderService{
		providerRepo: providerRepo,
	}
}

func (s *updateProviderService) Execute(ctx context.Context, cmd UpdateProviderCmd) (*UpdateProviderResult, error) {
	p, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to find provider", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	// Update name if provided
	if cmd.Name != nil {
		p.UpdateName(*cmd.Name)
	}

	// Update enabled if provided
	if cmd.Enabled != nil {
		p.UpdateEnabled(*cmd.Enabled)
	}

	// Update OIDC config if provided
	if cmd.OIDC != nil {
		oidc := p.OIDC()
		if oidc == nil {
			return nil, merr.New(merr.ErrBadRequest, "provider does not have OIDC configuration", nil)
		}

		if cmd.OIDC.IssuerURL != nil {
			if err := p.UpdateOIDCIssuerURL(*cmd.OIDC.IssuerURL); err != nil {
				return nil, merr.New(merr.ErrInternal, "failed to update OIDC issuer URL", err)
			}
		}
		if cmd.OIDC.RedirectURI != nil {
			if err := p.UpdateOIDCRedirectURI(*cmd.OIDC.RedirectURI); err != nil {
				return nil, merr.New(merr.ErrInternal, "failed to update OIDC redirect URI", err)
			}
		}
		if cmd.OIDC.ClientID != nil {
			return nil, merr.New(merr.ErrBadRequest, "updating OIDC client ID is not supported", nil)
		}
		if cmd.OIDC.ClientSecret != nil {
			if err := p.RotateOIDCSecret(*cmd.OIDC.ClientSecret); err != nil {
				return nil, merr.New(merr.ErrInternal, "failed to rotate OIDC client secret", err)
			}
		}
		if cmd.OIDC.Scopes != nil {
			return nil, merr.New(merr.ErrBadRequest, "updating OIDC scopes is not supported", nil)
		}
	}

	// Persist changes
	if err := s.providerRepo.Update(ctx, p); err != nil {
		return nil, merr.New(merr.ErrInternal, "failed to update provider", err)
	}

	return &UpdateProviderResult{
		Provider: NewProviderFromDomain(p),
	}, nil
}
