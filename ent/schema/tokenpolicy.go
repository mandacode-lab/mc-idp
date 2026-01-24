package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

// TokenPolicy holds the schema definition for the TokenPolicy entity.
type TokenPolicy struct {
	ent.Schema
}

// Fields of the TokenPolicy.
func (TokenPolicy) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("policy_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("name"),
		field.String("pool_id"),
		field.Enum("token_type").
			GoType(tokenpolicy.TokenType("")),
		field.JSON("audiences", []string{}),
		field.Int64("duration").
			Comment("Token duration in nanoseconds"),
		field.String("current_key_id").
			Optional().
			Nillable(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the TokenPolicy.
func (TokenPolicy) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("tokenPolicies").
			Field("pool_id").
			Required().
			Unique(),
		edge.From("currentSigningKey", SigningKey.Type).
			Ref("tokenPolicies").
			Field("current_key_id").
			Unique(),
	}
}

func (TokenPolicy) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("pool_id"),
		index.Fields("pool_id", "token_type").
			Unique(),
	}
}
