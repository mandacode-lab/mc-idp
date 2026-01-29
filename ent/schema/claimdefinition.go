package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
)

// ClaimDefinition holds the schema definition for the ClaimDefinition entity.
type ClaimDefinition struct {
	ent.Schema
}

// Fields of the ClaimDefinition.
func (ClaimDefinition) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.Int("pool_provider_id").
			Immutable(),
		field.String("claim_key").
			NotEmpty(),
		field.Enum("claim_target").
			GoType(poolprovider.ClaimTarget("")),
		field.Bool("required").
			Default(false),
		field.Enum("claim_format").
			GoType(poolprovider.ClaimFormat("")).
			Nillable(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the ClaimDefinition.
func (ClaimDefinition) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool_provider", PoolProvider.Type).
			Ref("claim_definitions").
			Unique().
			Required().
			Field("pool_provider_id").
			Immutable(),
	}
}
