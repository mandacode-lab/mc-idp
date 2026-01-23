package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type SigningKeyRepositoryListFilter struct {
	PoolID *pool.PoolID
	Active *bool
	KeyID  *signingkey.KeyID
}

type SigningKeyRepository interface {
	Create(ctx context.Context, key *signingkey.SigningKey) error
	CreateWithTx(ctx context.Context, tx Tx, key *signingkey.SigningKey) error
	Find(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID, opts ListOptions, filter *SigningKeyRepositoryListFilter) ([]*signingkey.SigningKey, error)
	FindActiveByPoolID(ctx context.Context, poolID pool.PoolID) (*signingkey.SigningKey, error)
	Update(ctx context.Context, key signingkey.SigningKey) error
	UpdateWithTx(ctx context.Context, tx Tx, key signingkey.SigningKey) error
	Delete(ctx context.Context, keyID signingkey.KeyID) error
	DeleteWithTx(ctx context.Context, tx Tx, keyID signingkey.KeyID) error
	DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error
}
