package provider

import (
	"time"
)

type ProviderInternalID string

func (i ProviderInternalID) String() string {
	return string(i)
}

type ProviderID string

func (p ProviderID) String() string {
	return string(p)
}

type ProviderName string

func (p ProviderName) String() string {
	return string(p)
}

type AuthProviderType string

func (apt AuthProviderType) String() string {
	return string(apt)
}

const (
	// AuthProviderTypeUserpass AuthProviderType = "USERPASS"
	AuthProviderTypeOIDC AuthProviderType = "OIDC"
)

func (apt AuthProviderType) Values() []string {
	return []string{
		string(AuthProviderTypeOIDC),
	}
}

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
