package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entsk "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// Find finds a signing key by key ID.
func (r *Repository) Find(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error) {
	e, err := r.client.SigningKey.Query().
		Where(entsk.KeyID(string(keyID))).
		Only(ctx)

	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(e), nil
}
