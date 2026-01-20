package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type PoolProvider struct {
	poolID     pool.PoolID
	providerID provider.ProviderID
	enabled    bool
	scopes     []string
	mappings   []*AttributeMapping
}

func NewPoolProvider(
	poolID pool.PoolID,
	providerID provider.ProviderID,
	enabled bool,
	scopes []string,
	mappings []*AttributeMapping,
) *PoolProvider {
	return &PoolProvider{
		poolID:     poolID,
		providerID: providerID,
		enabled:    enabled,
		scopes:     scopes,
		mappings:   mappings,
	}
}

// Getter methods
func (p *PoolProvider) PoolID() pool.PoolID             { return p.poolID }
func (p *PoolProvider) ProviderID() provider.ProviderID { return p.providerID }
func (p *PoolProvider) Enabled() bool                   { return p.enabled }
func (p *PoolProvider) Scopes() []string                { return p.scopes }
func (p *PoolProvider) Mappings() []*AttributeMapping   { return p.mappings }
