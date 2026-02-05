package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
)

var (
	DefaultTestPoolInternalID pool.PoolInternalID
	DefaultTestPoolID         pool.PoolID
	DefaultTestPoolName       pool.PoolName
	DefaultTestPoolDesc       pool.PoolDescription
	DefaultTestIssuer         pool.Issuer
	fixedTime                 time.Time
)

func init() {
	var err error
	DefaultTestPoolInternalID, err = pool.NewPoolInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestPoolID, err = pool.NewPoolID("test-pool-id-123")
	if err != nil {
		panic(err)
	}
	DefaultTestPoolName, err = pool.NewPoolName("test-pool")
	if err != nil {
		panic(err)
	}
	DefaultTestPoolDesc, err = pool.NewPoolDescription("Test pool description")
	if err != nil {
		panic(err)
	}
	DefaultTestIssuer, err = pool.NewIssuer("https://test.issuer.com")
	if err != nil {
		panic(err)
	}
	fixedTime = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
}

type PoolOption func(*poolBuilder)

type poolBuilder struct {
	internalID  *pool.PoolInternalID
	poolID      pool.PoolID
	name        pool.PoolName
	description pool.PoolDescription
	issuer      pool.Issuer
	createdAt   time.Time
	updatedAt   time.Time
}

func Pool(opts ...PoolOption) *pool.Pool {
	builder := &poolBuilder{
		internalID:  &DefaultTestPoolInternalID,
		poolID:      DefaultTestPoolID,
		name:        DefaultTestPoolName,
		description: DefaultTestPoolDesc,
		issuer:      DefaultTestIssuer,
		createdAt:   fixedTime,
		updatedAt:   fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return pool.NewPool(
		builder.internalID,
		builder.poolID,
		builder.name,
		builder.description,
		builder.issuer,
		builder.createdAt,
		builder.updatedAt,
	)
}

// Pool Options

func WithPoolInternalID(id pool.PoolInternalID) PoolOption {
	return func(b *poolBuilder) {
		b.internalID = &id
	}
}

func WithNoPoolInternalID() PoolOption {
	return func(b *poolBuilder) {
		b.internalID = nil
	}
}

func WithPoolID(poolID pool.PoolID) PoolOption {
	return func(b *poolBuilder) {
		b.poolID = poolID
	}
}

func WithPoolName(name pool.PoolName) PoolOption {
	return func(b *poolBuilder) {
		b.name = name
	}
}

func WithPoolDescription(description pool.PoolDescription) PoolOption {
	return func(b *poolBuilder) {
		b.description = description
	}
}

func WithPoolIssuer(issuer pool.Issuer) PoolOption {
	return func(b *poolBuilder) {
		b.issuer = issuer
	}
}

func WithPoolCreatedAt(createdAt time.Time) PoolOption {
	return func(b *poolBuilder) {
		b.createdAt = createdAt
	}
}

func WithPoolUpdatedAt(updatedAt time.Time) PoolOption {
	return func(b *poolBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithPoolTimestamps(createdAt, updatedAt time.Time) PoolOption {
	return func(b *poolBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}
