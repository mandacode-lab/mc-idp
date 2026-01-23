package provider

import "time"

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
