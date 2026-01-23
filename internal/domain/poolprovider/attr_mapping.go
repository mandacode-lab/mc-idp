package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

type ProviderAttributeName string

func (p ProviderAttributeName) String() string {
	return string(p)
}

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

func (am *AttributeMapping) AttributeID() attr.AttributeID           { return am.attributeID }
func (am *AttributeMapping) ProviderAttrName() ProviderAttributeName { return am.providerAttrName }
