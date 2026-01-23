package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

// Provider holds the schema definition for the Provider entity.
type Provider struct {
	ent.Schema
}

// Fields of the Provider.
func (Provider) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("provider_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("name").
			NotEmpty(),
		field.Enum("provider").
			GoType(provider.AuthProviderType("")),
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
			Unique(),
		edge.To("user_providers", UserProvider.Type),
	}
}
