package provider

import (
	"errors"
	"time"
)

type ProviderInternalID string

func (i ProviderInternalID) String() string {
	return string(i)
}

func NewProviderInternalID(value string) (ProviderInternalID, error) {
	if value == "" {
		return "", errors.New("provider internal ID cannot be empty")
	}
	return ProviderInternalID(value), nil
}

type ProviderID string

func (p ProviderID) String() string {
	return string(p)
}

func NewProviderID(value string) (ProviderID, error) {
	if value == "" {
		return "", errors.New("provider ID cannot be empty")
	}
	return ProviderID(value), nil
}

type ProviderName string

func (p ProviderName) String() string {
	return string(p)
}

func NewProviderName(value string) (ProviderName, error) {
	if value == "" {
		return "", errors.New("provider name cannot be empty")
	}
	return ProviderName(value), nil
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

func NewAuthProviderType(value string) (AuthProviderType, error) {
	if value == "" {
		return "", errors.New("auth provider type cannot be empty")
	}
	providerType := AuthProviderType(value)
	validTypes := providerType.Values()
	for _, validType := range validTypes {
		if value == validType {
			return providerType, nil
		}
	}
	return "", errors.New("invalid auth provider type: " + value)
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
