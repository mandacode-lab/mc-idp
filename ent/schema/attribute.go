package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/mandacode-com/mandacode-idp/internal/domain/attr"
)

// Attribute holds the schema definition for the Attribute entity.
type Attribute struct {
	ent.Schema
}

// Fields of the Attribute.
func (Attribute) Fields() []ent.Field {
	return []ent.Field{
		field.String("id"),
		field.String("attribute_id").
			NotEmpty().
			Immutable().
			Unique(),
		field.String("name").
			NotEmpty(),
		field.Enum("data_type").
			GoType(attr.AttributeDataType("")),
		field.Bool("system").
			Default(false),
		field.Time("created_at").
			Default(time.Now),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the Attribute.
func (Attribute) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("pool_attributes", PoolAttribute.Type),
		edge.To("user_attributes", UserAttribute.Type),
		edge.To("pool_provider_mappings", PoolProviderAttrMapping.Type),
	}
}
