package repo

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type RawSigningKey struct {
	signingkey.SigningKey
	PrivateKeyPEM []byte
}

type SigningKeyRepository interface {
	Find(ctx context.Context, keyID signingkey.KeyID) (*signingkey.SigningKey, error)
	FindByPoolID(ctx context.Context, poolID pool.PoolID) ([]*signingkey.SigningKey, error)
	FindActiveByPoolID(ctx context.Context, poolID pool.PoolID) (*signingkey.SigningKey, error)
	Update(ctx context.Context, key signingkey.SigningKey) error
	Delete(ctx context.Context, keyID signingkey.KeyID) error
	DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error
}

type RawSigningKeyRepository interface {
	Create(ctx context.Context, key RawSigningKey) error
	Find(ctx context.Context, keyID signingkey.KeyID) (*RawSigningKey, error)
}
