package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// UserProvider holds the schema definition for the UserProvider entity.
type UserProvider struct {
	ent.Schema
}

// Fields of the UserProvider.
func (UserProvider) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique().
			Immutable(),
		field.Int64("user_id").
			Immutable(),
		field.Int("provider_id").
			Immutable(),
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
			Required().
			Unique().
			Field("user_id").
			Immutable(),
		edge.From("provider", Provider.Type).
			Ref("user_providers").
			Required().
			Unique().
			Field("provider_id").
			Immutable(),
	}
}

func (UserProvider) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "provider_id").
			Unique(),
		index.Fields("provider_id", "provider_uid").
			Unique(),
	}
}
