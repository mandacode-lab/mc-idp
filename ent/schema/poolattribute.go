package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PoolAttribute holds the schema definition for the PoolAttribute entity.
type PoolAttribute struct {
	ent.Schema
}

// Fields of the PoolAttribute.
func (PoolAttribute) Fields() []ent.Field {
	return []ent.Field{
		field.String("pool_id"),
		field.String("attribute_id"),
		field.Bool("required").
			Default(false),
		field.Bool("mutable").
			Default(false),
	}
}

// Edges of the PoolAttribute.
func (PoolAttribute) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("attributes").
			Field("pool_id").
			Required().
			Unique(),
		edge.From("attribute", Attribute.Type).
			Ref("pool_attributes").
			Field("attribute_id").
			Required().
			Unique(),
	}
}

func (PoolAttribute) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_id", "attribute_id").
			Unique(),
	}
}
