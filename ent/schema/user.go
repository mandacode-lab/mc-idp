package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("subject").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("pool_id"),
		field.Strings("roles"),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("users").
			Field("pool_id").
			Required().
			Unique(),
		edge.To("attributes", UserAttribute.Type),
		edge.To("providers", UserProvider.Type),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("subject").
			Unique(),
	}
}
