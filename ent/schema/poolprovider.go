package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PoolProvider holds the schema definition for the PoolProvider entity.
type PoolProvider struct {
	ent.Schema
}

// Fields of the PoolProvider.
func (PoolProvider) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.Int("pool_id").
			Immutable(),
		field.Int("provider_id").
			Immutable(),
		field.Bool("enabled").
			Default(true),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the PoolProvider.
func (PoolProvider) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("providers").
			Required().
			Field("pool_id").
			Unique().
			Immutable(),
		edge.From("provider", Provider.Type).
			Ref("pool_providers").
			Required().
			Unique().
			Field("provider_id").
			Immutable(),
		edge.To("claim_definitions", ClaimDefinition.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (PoolProvider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_id", "provider_id").
			Unique(),
	}
}
