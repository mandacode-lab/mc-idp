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

func (pp *PoolProvider) PoolID() pool.PoolID             { return pp.poolID }
func (pp *PoolProvider) ProviderID() provider.ProviderID { return pp.providerID }
func (pp *PoolProvider) Enabled() bool                   { return pp.enabled }
func (pp *PoolProvider) Scopes() []string                { return pp.scopes }
func (pp *PoolProvider) Mappings() []*AttributeMapping   { return pp.mappings }
