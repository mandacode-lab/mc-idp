package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// PoolProvider holds the schema definition for the PoolProvider entity.
type PoolProvider struct {
	ent.Schema
}

// Fields of the PoolProvider.
func (PoolProvider) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("pool_id"),
		field.String("provider_id").
			Immutable(),
		field.Enum("provider_type").
			GoType(provider.AuthProviderType("")).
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
			Field("pool_id").
			Required().
			Unique(),
		edge.From("provider", Provider.Type).
			Ref("pool_providers").
			Field("provider_id").
			Required().
			Unique().
			Immutable(),
		edge.To("attribute_mappings", PoolProviderAttrMapping.Type),
	}
}

func (PoolProvider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_id", "provider_id").
			Unique(),
	}
}
