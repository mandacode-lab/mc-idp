package pool

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type PoolProvider struct {
	PoolID     PoolID
	ProviderID provider.ProviderID
	Enabled    bool
	Scopes     []string
	Mappings   []*AttributeMapping
}
