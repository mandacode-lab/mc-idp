package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Pool holds the schema definition for the Pool entity.
type Pool struct {
	ent.Schema
}

// Fields of the Pool.
func (Pool) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.String("pool_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("name").
			NotEmpty(),
		field.String("description").
			Optional(),
		field.String("issuer").
			Optional(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Pool.
func (Pool) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("providers", PoolProvider.Type),
		edge.To("clients", AppClient.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("users", User.Type),
		edge.To("tokenPolicies", TokenPolicy.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (Pool) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_id").
			Unique(),
		index.Fields("name").
			Unique(),
	}
}
