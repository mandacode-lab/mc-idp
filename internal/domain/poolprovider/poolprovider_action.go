package poolprovider

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

func (pp *PoolProvider) SetAttributeMapping(mapping *AttributeMapping) {
	pp.mappings[mapping.AttributeID()] = mapping
	pp.updatedAt = time.Now()
}

func (pp *PoolProvider) RemoveAttributeMapping(attributeID attr.AttributeID) {
	delete(pp.mappings, attributeID)
	pp.updatedAt = time.Now()
}

func (pp *PoolProvider) UpdateEnabled(enabled bool) {
	pp.enabled = enabled
	pp.updatedAt = time.Now()
}
