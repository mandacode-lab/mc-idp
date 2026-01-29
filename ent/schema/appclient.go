package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AppClient holds the schema definition for the AppClient entity.
type AppClient struct {
	ent.Schema
}

// Fields of the AppClient.
func (AppClient) Fields() []ent.Field {
	return []ent.Field{
		field.Int("id").
			Unique().
			Immutable(),
		field.String("client_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.Bytes("encrypted_secret").
			Sensitive().
			Comment("encrypted client secret"),
		field.String("name").
			NotEmpty(),
		field.Strings("audiences"),
		field.Int("pool_id").
			Immutable(),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the AppClient.
func (AppClient) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("clients").
			Required().
			Field("pool_id").
			Unique().
			Immutable(),
	}
}

func (AppClient) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("client_id").
			Unique(),
	}
}
