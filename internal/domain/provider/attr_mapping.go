package provider

import "github.com/mandacode-com/mandacode-idp/internal/domain/attr"

type ProviderAttributeMapping struct {
	providerID       ProviderID
	attributeID      attr.AttributeID
	providerAttrName string
}

func NewProviderAttributeMapping(
	providerID ProviderID,
	attributeID attr.AttributeID,
	providerAttrName string,
) *ProviderAttributeMapping {
	return &ProviderAttributeMapping{
		providerID:       providerID,
		attributeID:      attributeID,
		providerAttrName: providerAttrName,
	}
}

// Getter methods
func (p *ProviderAttributeMapping) ProviderID() ProviderID        { return p.providerID }
func (p *ProviderAttributeMapping) AttributeID() attr.AttributeID { return p.attributeID }
func (p *ProviderAttributeMapping) ProviderAttrName() string      { return p.providerAttrName }
