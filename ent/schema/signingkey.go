package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
)

// SigningKey holds the schema definition for the SigningKey entity.
type SigningKey struct {
	ent.Schema
}

// Fields of the SigningKey.
func (SigningKey) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.String("key_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.Enum("algorithm").
			GoType(signingkey.KeyAlgorithm("")),
		field.Bytes("encrypted_secret").
			Sensitive().
			Comment("KMS encrypted signing key material"),
		field.Bytes("public_key").
			Optional().
			Nillable().
			Comment("Public key for asymmetric algorithms"),
		field.Enum("key_format").
			GoType(signingkey.KeyFormat("")).
			Default(string(signingkey.KeyFormatPEM)).
			Comment("Format of the public key (PEM or DER)"),
		field.Time("created_at").
			Default(time.Now),
	}
}

// Edges of the SigningKey.
func (SigningKey) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("tokenPolicies", TokenPolicy.Type),
	}
}

func (SigningKey) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("key_id").
			Unique(),
	}
}
