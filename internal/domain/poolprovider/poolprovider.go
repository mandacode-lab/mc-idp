package poolprovider

import (
	"errors"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ProviderAttributeName string

func (p ProviderAttributeName) String() string {
	return string(p)
}

func NewProviderAttributeName(value string) (ProviderAttributeName, error) {
	if value == "" {
		return "", errors.New("provider attribute name cannot be empty")
	}
	return ProviderAttributeName(value), nil
}

type PoolProvider struct {
	poolID     pool.PoolInternalID
	providerID provider.ProviderInternalID
	enabled    bool
	mappings   map[attr.AttributeID]*AttributeMapping
	createdAt  time.Time
	updatedAt  time.Time
}

func NewPoolProvider(
	poolID pool.PoolInternalID,
	providerID provider.ProviderInternalID,
	enabled bool,
	mappings []*AttributeMapping,
	createdAt time.Time,
	updatedAt time.Time,
) *PoolProvider {
	// Convert slice to map
	mappingMap := make(map[attr.AttributeID]*AttributeMapping)
	for _, mapping := range mappings {
		mappingMap[mapping.AttributeID()] = mapping
	}

	return &PoolProvider{
		poolID:     poolID,
		providerID: providerID,
		enabled:    enabled,
		mappings:   mappingMap,
		createdAt:  createdAt,
		updatedAt:  updatedAt,
	}
}

func (pp *PoolProvider) PoolID() pool.PoolInternalID { return pp.poolID }
func (pp *PoolProvider) ProviderID() provider.ProviderInternalID {
	return pp.providerID
}
func (pp *PoolProvider) Enabled() bool { return pp.enabled }
func (pp *PoolProvider) Mappings() map[attr.AttributeID]*AttributeMapping {
	return pp.mappings
}
func (pp *PoolProvider) CreatedAt() time.Time { return pp.createdAt }
func (pp *PoolProvider) UpdatedAt() time.Time { return pp.updatedAt }
