package provider

import (
	"errors"
	"time"
)

// General provider actions
func (p *Provider) UpdateOIDC(oidc OIDCProvider) {
	p.oidc = &oidc
	p.updatedAt = time.Now()
}

func (p *Provider) UpdateName(newName ProviderName) {
	p.name = newName
	p.updatedAt = time.Now()
}

func (p *Provider) UpdateEnabled(newEnabled bool) {
	p.enabled = newEnabled
	p.updatedAt = time.Now()
}

// OIDC-specific actions
func (p *Provider) IsOIDC() bool {
	return p.provider == AuthProviderTypeOIDC && p.oidc != nil
}

func (p *Provider) UpdateOIDCIssuerURL(issuerURL IssuerURL) error {
	if !p.IsOIDC() {
		return errors.New("provider is not OIDC")
	}
	p.oidc.issuerURL = issuerURL
	p.updatedAt = time.Now()
	return nil
}

func (p *Provider) UpdateOIDCRedirectURI(redirectURI RedirectURI) error {
	if !p.IsOIDC() {
		return errors.New("provider is not OIDC")
	}
	p.oidc.redirectURI = redirectURI
	p.updatedAt = time.Now()
	return nil
}

func (p *Provider) RotateOIDCSecret(secret EncryptedClientSecret) error {
	if !p.IsOIDC() {
		return errors.New("provider is not OIDC")
	}
	p.oidc.clientSecret = secret
	p.updatedAt = time.Now()
	return nil
}
