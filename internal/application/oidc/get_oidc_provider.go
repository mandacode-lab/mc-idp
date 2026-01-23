package oidc

import (
	"context"

	"github.com/go-mandacode/merr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

type GetOIDCProviderCmd struct {
	ProviderID provider.ProviderID
}

type GetOIDCProviderResult struct {
	IssuerURL   provider.IssuerURL
	ClientID    provider.ClientID
	RedirectURI provider.RedirectURI
	Scopes      []provider.Scope
}

type GetOIDCProviderService interface {
	Execute(ctx context.Context, cmd GetOIDCProviderCmd) (*GetOIDCProviderResult, error)
}

type getOIDCProviderService struct {
	providerRepo repo.ProviderRepository
}

func NewGetOIDCProviderService(providerRepo repo.ProviderRepository) GetOIDCProviderService {
	return &getOIDCProviderService{
		providerRepo: providerRepo,
	}
}

var _ GetOIDCProviderService = (*getOIDCProviderService)(nil)

func (s *getOIDCProviderService) Execute(ctx context.Context, cmd GetOIDCProviderCmd) (*GetOIDCProviderResult, error) {
	p, err := s.providerRepo.FindByProviderID(ctx, cmd.ProviderID)
	if err != nil {
		return nil, merr.New(merr.ErrInternalServerError, "failed to find provider", err)
	}

	if p == nil {
		return nil, merr.New(merr.ErrNotFound, "provider not found", nil)
	}

	oidc := p.OIDC()
	if oidc == nil {
		return nil, merr.New(merr.ErrNotFound, "OIDC provider not found", nil)
	}

	return &GetOIDCProviderResult{
		IssuerURL:   oidc.IssuerURL(),
		ClientID:    oidc.ClientID(),
		RedirectURI: oidc.RedirectURI(),
		Scopes:      oidc.Scopes(),
	}, nil
}
