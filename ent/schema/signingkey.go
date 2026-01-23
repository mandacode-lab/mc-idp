package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// SigningKey holds the schema definition for the SigningKey entity.
type SigningKey struct {
	ent.Schema
}

// Fields of the SigningKey.
func (SigningKey) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("pool_id"),
		field.Enum("algorithm").
			GoType(signingkey.KeyAlgorithm("")),
		field.Enum("status").
			GoType(signingkey.KeyStatus("")),
		field.Bytes("encrypted_secret").
			Sensitive().
			Comment("KMS encrypted signing key material"),
		field.Time("rotated_at").
			Optional().
			Nillable(),
		field.Time("expires_at").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the SigningKey.
func (SigningKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("signing_keys").
			Field("pool_id").
			Required().
			Unique(),
	}
}
