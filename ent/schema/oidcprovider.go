package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// OIDCProvider holds the schema definition for the OIDCProvider entity.
type OIDCProvider struct {
	ent.Schema
}

// Fields of the OIDCProvider.
func (OIDCProvider) Fields() []ent.Field {
	return []ent.Field{
		field.String("provider_id"),
		field.String("issuer_url").
			NotEmpty(),
		field.String("client_id").
			NotEmpty(),
		field.String("encrypted_client_secret").
			Sensitive().
			Comment("encrypted OIDC client secret"),
		field.String("redirect_uri").
			NotEmpty(),
		field.Strings("scopes"),
	}
}

// Edges of the OIDCProvider.
func (OIDCProvider) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("provider", Provider.Type).
			Ref("oidc").
			Field("provider_id").
			Required().
			Unique(),
	}
}
