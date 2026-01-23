package signingkey

import (
	"context"

	enttx "github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create creates a new signing key.
func (r *Repository) Create(ctx context.Context, key *signingkey.SigningKey) error {
	create := r.client.SigningKey.Create().
		SetID(key.ID().String()).
		SetPoolID(key.PoolID().String()).
		SetAlgorithm(key.Algorithm()).
		SetStatus(key.Status()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.RotatedAt() != nil {
		create = create.SetRotatedAt(*key.RotatedAt())
	}
	if key.ExpiresAt() != nil {
		create = create.SetExpiresAt(*key.ExpiresAt())
	}

	_, err := create.Save(ctx)
	return err
}

// CreateWithTx creates a new signing key within a transaction.
func (r *Repository) CreateWithTx(ctx context.Context, tx repo.Tx, key *signingkey.SigningKey) error {
	entTx := enttx.ExtractEntTx(tx)
	if entTx == nil {
		return r.Create(ctx, key)
	}

	create := entTx.SigningKey.Create().
		SetID(key.ID().String()).
		SetPoolID(key.PoolID().String()).
		SetAlgorithm(key.Algorithm()).
		SetStatus(key.Status()).
		SetEncryptedSecret(key.Secret().Bytes())

	if key.RotatedAt() != nil {
		create = create.SetRotatedAt(*key.RotatedAt())
	}
	if key.ExpiresAt() != nil {
		create = create.SetExpiresAt(*key.ExpiresAt())
	}

	_, err := create.Save(ctx)
	return err
}
