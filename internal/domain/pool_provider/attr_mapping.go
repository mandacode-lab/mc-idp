package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type AttributeMapping struct {
	attributeID      attr.AttributeID
	providerAttrName ProviderAttributeName
}

func NewAttributeMapping(
	attributeID attr.AttributeID,
	providerAttrName ProviderAttributeName,
) *AttributeMapping {
	return &AttributeMapping{
		attributeID:      attributeID,
		providerAttrName: providerAttrName,
	}
}

// Getter methods
func (p *AttributeMapping) AttributeID() attr.AttributeID           { return p.attributeID }
func (p *AttributeMapping) ProviderAttrName() ProviderAttributeName { return p.providerAttrName }
