package provider

import (
	"time"
)

type Provider struct {
	id         ProviderInternalID
	providerID ProviderID
	name       ProviderName
	provider   AuthProviderType
	enabled    bool
	oidc       *OIDCProvider
	createdAt  time.Time
	updatedAt  time.Time
}

func NewProvider(
	internalID ProviderInternalID,
	providerID ProviderID,
	name ProviderName,
	provider AuthProviderType,
	enabled bool,
	oidc *OIDCProvider,
	createdAt time.Time,
	updatedAt time.Time,
) *Provider {
	return &Provider{
		id:         internalID,
		providerID: providerID,
		name:       name,
		provider:   provider,
		enabled:    enabled,
		oidc:       oidc,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (p *Provider) InternalID() ProviderInternalID { return p.id }
func (p *Provider) ProviderID() ProviderID         { return p.providerID }
func (p *Provider) Name() ProviderName             { return p.name }
func (p *Provider) Provider() AuthProviderType     { return p.provider }
func (p *Provider) Enabled() bool                  { return p.enabled }
func (p *Provider) OIDC() *OIDCProvider            { return p.oidc }
func (p *Provider) CreatedAt() time.Time           { return p.createdAt }
func (p *Provider) UpdatedAt() time.Time           { return p.updatedAt }
