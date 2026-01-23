package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// PoolClient holds the schema definition for the PoolClient entity.
type PoolClient struct {
	ent.Schema
}

// Fields of the PoolClient.
func (PoolClient) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("client_id").
			NotEmpty().
			Unique(),
		field.String("encrypted_secret").
			Sensitive().
			Comment("encrypted client secret"),
		field.String("name").
			NotEmpty(),
		field.Strings("audiences"),
		field.String("pool_id"),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the PoolClient.
func (PoolClient) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("pool", Pool.Type).
			Ref("clients").
			Field("pool_id").
			Required().
			Unique(),
	}
}
