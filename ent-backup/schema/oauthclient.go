package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
)

// OAuthClient holds the schema definition for the OAuthClient entity.
type OAuthClient struct {
	ent.Schema
}

// Fields of the OAuthClient.
func (OAuthClient) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Unique(),
		field.UUID("public_id", uuid.UUID{}).
			Default(uuid.New).
			Unique(),
		field.String("ssam_client_id").
			NotEmpty(),
		field.Enum("provider").
			GoType(vo.Provider("")),
		field.String("oauth_client_id").
			NotEmpty(),
		field.String("oauth_secret_encrypted").
			NotEmpty(),
		field.String("oauth_secret_nonce").
			NotEmpty(),
		field.String("encryption_key_version").
			Default("default"),
		field.String("redirect_uri").
			Optional(),
		field.Strings("scopes").
			Optional(),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Indexes of the OAuthClient.
func (OAuthClient) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ssam_client_id", "provider").
			Unique(),
	}
}

// Edges of the OAuthClient.
func (OAuthClient) Edges() []ent.Edge {
	return nil
}
