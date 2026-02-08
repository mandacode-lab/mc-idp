package jwk

import (
	"context"
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
)

type JWKSet struct {
	PoolID    pool.PoolID
	Keys      []JWK
	CreatedAt time.Time
}

type JWKCacheStore interface {
	Save(ctx context.Context, jwkSet *JWKSet) error
	GetByPoolID(ctx context.Context, poolID pool.PoolID) (*JWKSet, error)
	DeleteByPoolID(ctx context.Context, poolID pool.PoolID) error
}
