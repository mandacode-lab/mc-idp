package poolprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type PoolProvider struct {
	poolID           pool.PoolInternalID
	providerID       provider.ProviderInternalID
	enabled          bool
	claimDefinitions map[ClaimKey]*ClaimDefinition
	createdAt        time.Time
	updatedAt        time.Time
}

func NewPoolProvider(
	poolID pool.PoolInternalID,
	providerID provider.ProviderInternalID,
	enabled bool,
	claimDefinitions map[ClaimKey]*ClaimDefinition,
	createdAt time.Time,
	updatedAt time.Time,
) *PoolProvider {
	return &PoolProvider{
		poolID:           poolID,
		providerID:       providerID,
		enabled:          enabled,
		claimDefinitions: claimDefinitions,
		createdAt:        createdAt,
		updatedAt:        updatedAt,
	}
}

func (pp *PoolProvider) PoolID() pool.PoolInternalID             { return pp.poolID }
func (pp *PoolProvider) ProviderID() provider.ProviderInternalID { return pp.providerID }
func (pp *PoolProvider) Enabled() bool                           { return pp.enabled }
func (pp *PoolProvider) ClaimDefinitions() map[ClaimKey]*ClaimDefinition {
	return pp.claimDefinitions
}
func (pp *PoolProvider) CreatedAt() time.Time { return pp.createdAt }
func (pp *PoolProvider) UpdatedAt() time.Time { return pp.updatedAt }
