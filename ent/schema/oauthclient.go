package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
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
			NotEmpty().
			Unique(),
		field.Enum("provider").
			GoType(sharedval.Provider("")),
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

// Edges of the OAuthClient.
func (OAuthClient) Edges() []ent.Edge {
	return nil
}
