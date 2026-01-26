package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type SigningKeyRepositoryListFilter struct {
	PoolID *pool.PoolInternalID
	Active *bool
	KeyID  *signingkey.KeyID
}

type SigningKeyRepository interface {
	Create(ctx context.Context, key *signingkey.SigningKey) (*signingkey.SigningKey, error)
	CreateTx(ctx context.Context, tx Tx, key *signingkey.SigningKey) (*signingkey.SigningKey, error)
	Update(ctx context.Context, key signingkey.SigningKey) error
	UpdateTx(ctx context.Context, tx Tx, key signingkey.SigningKey) error
	Delete(ctx context.Context, keyID signingkey.KeyID) error
	DeleteTx(ctx context.Context, tx Tx, keyID signingkey.KeyID) error
	FindByID(ctx context.Context, id signingkey.SigningKeyInternalID) (*signingkey.SigningKey, error)
	FindByKeyID(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error)
}
