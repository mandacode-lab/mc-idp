package poolprovider

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// toDomain converts an ent.PoolProvider to a domain poolprovider.PoolProvider.
func toDomain(e *ent.PoolProvider) *poolprovider.PoolProvider {
	if e == nil {
		return nil
	}

	var mappings []*poolprovider.AttributeMapping
	if e.Edges.AttributeMappings != nil {
		mappings = make([]*poolprovider.AttributeMapping, len(e.Edges.AttributeMappings))
		for i, m := range e.Edges.AttributeMappings {
			mappings[i] = poolprovider.NewAttributeMapping(
				attr.AttributeID(m.AttributeID),
				poolprovider.ProviderAttributeName(m.ProviderAttrName),
			)
		}
	}

	return poolprovider.NewPoolProvider(
		pool.PoolInternalID(e.PoolID),
		provider.ProviderInternalID(e.ProviderID),
		e.Enabled,
		mappings,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.PoolProvider to domain pool providers.
func toDomainList(entities []*ent.PoolProvider) []*poolprovider.PoolProvider {
	result := make([]*poolprovider.PoolProvider, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// toAttributeView converts an ent.PoolProvider to a repo.PoolProviderAttributeView.
func toAttributeView(e *ent.PoolProvider) *repo.PoolProviderAttributeView {
	if e == nil {
		return nil
	}

	attrMappings := make(map[attr.AttributeID]*attr.Attribute)
	if e.Edges.AttributeMappings != nil {
		for _, m := range e.Edges.AttributeMappings {
			if m.Edges.Attribute != nil {
				a := m.Edges.Attribute
				attrMappings[attr.AttributeID(m.AttributeID)] = attr.NewAttribute(
					attr.AttributeInternalID(a.ID),
					attr.AttributeID(a.AttributeID),
					attr.AttributeName(a.Name),
					a.DataType,
					a.System,
					a.CreatedAt,
					a.UpdatedAt,
				)
			}
		}
	}

	return &repo.PoolProviderAttributeView{
		PoolID:            pool.PoolInternalID(e.PoolID),
		ProviderID:        provider.ProviderInternalID(e.ProviderID),
		Enabled:           e.Enabled,
		AttributeMappings: attrMappings,
	}
}
