package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// UserProvider holds the schema definition for the UserProvider entity.
type UserProvider struct {
	ent.Schema
}

// Fields of the UserProvider.
func (UserProvider) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("user_id"),
		field.String("provider_id"),
		field.String("provider_uid").
			NotEmpty(),
		field.Time("created_at").
			Default(time.Now),
	}
}

// Edges of the UserProvider.
func (UserProvider) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("providers").
			Field("user_id").
			Required().
			Unique(),
		edge.From("provider", Provider.Type).
			Ref("user_providers").
			Field("provider_id").
			Required().
			Unique(),
	}
}
