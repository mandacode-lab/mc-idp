package signingkey

import (
	"context"
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/persistence/tx"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// Create implements [repo.SigningKeyRepository].
func (r *signingKeyRepository) Create(ctx context.Context, key *signingkey.SigningKey) (*signingkey.SigningKey, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, err
	}

	created, err := r.create(ctx, tx, key)
	if err != nil {
		_ = tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// CreateTx implements [repo.SigningKeyRepository].
func (r *signingKeyRepository) CreateTx(ctx context.Context, repoTx repo.Tx, key *signingkey.SigningKey) (*signingkey.SigningKey, error) {
	entTx := tx.ExtractEntTx(repoTx)
	if entTx == nil {
		return r.Create(ctx, key)
	}

	created, err := r.create(ctx, entTx, key)
	if err != nil {
		return nil, err
	}

	return toDomain(created), nil
}

// create handles the actual creation logic within a transaction
func (r *signingKeyRepository) create(ctx context.Context, tx *ent.Tx, key *signingkey.SigningKey) (*ent.SigningKey, error) {
	builder := tx.SigningKey.Create().
		SetKeyID(key.KID().String()).
		SetAlgorithm(key.Algorithm()).
		SetEncryptedSecret(key.Secret().Bytes()).
		SetCreatedAt(time.Now())

	if key.Public() != nil {
		builder.SetPublicKey(key.Public().Bytes())
	}

	return builder.Save(ctx)
}
