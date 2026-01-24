package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PoolProviderAttrMapping holds the schema definition for the PoolProviderAttrMapping entity.
type PoolProviderAttrMapping struct {
	ent.Schema
}

// Fields of the PoolProviderAttrMapping.
func (PoolProviderAttrMapping) Fields() []ent.Field {
	return []ent.Field{
		field.String("pool_provider_id"),
		field.String("attribute_id"),
		field.String("provider_attr_name").
			NotEmpty(),
	}
}

// Edges of the PoolProviderAttrMapping.
func (PoolProviderAttrMapping) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool_provider", PoolProvider.Type).
			Ref("attribute_mappings").
			Field("pool_provider_id").
			Required().
			Unique(),
		edge.From("attribute", Attribute.Type).
			Ref("pool_provider_mappings").
			Field("attribute_id").
			Required().
			Unique(),
	}
}

func (PoolProviderAttrMapping) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_provider_id", "attribute_id").
			Unique(),
	}
}
