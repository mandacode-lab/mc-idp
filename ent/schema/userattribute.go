package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// UserAttribute holds the schema definition for the UserAttribute entity.
type UserAttribute struct {
	ent.Schema
}

// Fields of the UserAttribute.
func (UserAttribute) Fields() []ent.Field {
	return []ent.Field{
		field.String("user_id"),
		field.String("attribute_id"),
		field.String("value"),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the UserAttribute.
func (UserAttribute) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("user", User.Type).
			Ref("attributes").
			Field("user_id").
			Required().
			Unique(),
		edge.From("attribute", Attribute.Type).
			Ref("user_attributes").
			Field("attribute_id").
			Required().
			Unique(),
	}
}

func (UserAttribute) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "attribute_id").
			Unique(),
	}
}
