package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// Provider holds the schema definition for the Provider entity.
type Provider struct {
	ent.Schema
}

// Fields of the Provider.
func (Provider) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.String("provider_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("name").
			NotEmpty(),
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

// Edges of the Provider.
func (Provider) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("pool_providers", PoolProvider.Type),
		edge.To("oidc", OIDCProvider.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("user_providers", UserProvider.Type),
	}
}

func (Provider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("provider_id").
			Unique(),
		index.Fields("name").
			Unique(),
	}
}
