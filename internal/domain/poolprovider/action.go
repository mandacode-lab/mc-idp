package poolprovider

import (
	"time"
)

func (pp *PoolProvider) UpdateEnabled(enabled bool) {
	pp.enabled = enabled
	pp.updatedAt = time.Now()
}

func (pp *PoolProvider) AddClaimDefinition(claimDef *ClaimDefinition) {
	pp.claimDefinitions[claimDef.ClaimKey()] = claimDef
	pp.updatedAt = time.Now()
}

func (pp *PoolProvider) RemoveClaimDefinition(claimKey ClaimKey) {
	delete(pp.claimDefinitions, claimKey)
	pp.updatedAt = time.Now()
}
