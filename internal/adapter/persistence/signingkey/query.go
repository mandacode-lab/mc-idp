package signingkey

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/ent"
	entkey "github.com/mandacode-com/mandacode-idp/ent/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// FindByID implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) FindByID(ctx context.Context, id signingkey.SigningKeyInternalID) (*signingkey.SigningKey, error) {
	k, err := r.client.SigningKey.Query().
		Where(entkey.IDEQ(id.Int64())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(k), nil
}

// FindByKeyID implements [repo.SigningKeyRepository].
func (r *SigningKeyRepository) FindByKeyID(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error) {
	k, err := r.client.SigningKey.Query().
		Where(entkey.KeyIDEQ(keyID.String())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return toDomain(k), nil
}
