package provider

import (
	"errors"
	"time"
)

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
