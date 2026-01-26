package poolprovider

import (
	"time"
)

func (pp *PoolProvider) UpdateEnabled(enabled bool) {
	pp.enabled = enabled
	pp.updatedAt = time.Now()
}
