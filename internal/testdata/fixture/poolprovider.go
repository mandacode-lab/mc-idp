package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/poolprovider"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

var (
	DefaultTestPoolProviderPoolID  pool.PoolInternalID
	DefaultTestPoolProviderProvID provider.ProviderInternalID
)

func init() {
	var err error
	DefaultTestPoolProviderPoolID = DefaultTestPoolInternalID
	DefaultTestPoolProviderProvID, err = provider.NewProviderInternalID(1)
	if err != nil {
		panic(err)
	}
}

type PoolProviderOption func(*poolProviderBuilder)

type poolProviderBuilder struct {
	poolID           pool.PoolInternalID
	providerID       provider.ProviderInternalID
	enabled          bool
	claimDefinitions map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition
	createdAt        time.Time
	updatedAt        time.Time
}

func PoolProvider(opts ...PoolProviderOption) *poolprovider.PoolProvider {
	builder := &poolProviderBuilder{
		poolID:           DefaultTestPoolProviderPoolID,
		providerID:       DefaultTestPoolProviderProvID,
		enabled:          true,
		claimDefinitions: make(map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition),
		createdAt:        fixedTime,
		updatedAt:        fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return poolprovider.NewPoolProvider(
		builder.poolID,
		builder.providerID,
		builder.enabled,
		builder.claimDefinitions,
		builder.createdAt,
		builder.updatedAt,
	)
}

// PoolProvider Options

func WithPoolProviderPoolID(poolID pool.PoolInternalID) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.poolID = poolID
	}
}

func WithPoolProviderProviderID(providerID provider.ProviderInternalID) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.providerID = providerID
	}
}

func WithPoolProviderEnabled(enabled bool) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.enabled = enabled
	}
}

func WithPoolProviderClaimDefinitions(claimDefinitions map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.claimDefinitions = claimDefinitions
	}
}

func WithPoolProviderClaimDefinition(claimKey poolprovider.ClaimKey, claimDef *poolprovider.ClaimDefinition) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		if b.claimDefinitions == nil {
			b.claimDefinitions = make(map[poolprovider.ClaimKey]*poolprovider.ClaimDefinition)
		}
		b.claimDefinitions[claimKey] = claimDef
	}
}

func WithPoolProviderCreatedAt(createdAt time.Time) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.createdAt = createdAt
	}
}

func WithPoolProviderUpdatedAt(updatedAt time.Time) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithPoolProviderTimestamps(createdAt, updatedAt time.Time) PoolProviderOption {
	return func(b *poolProviderBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}

// ClaimDefinition creates a test ClaimDefinition
func ClaimDefinition(opts ...ClaimDefinitionOption) *poolprovider.ClaimDefinition {
	claimKey, _ := poolprovider.NewClaimKey("test_claim")
	claimTarget, _ := poolprovider.NewClaimTarget("CUSTOM")

	builder := &claimDefinitionBuilder{
		claimKey:    claimKey,
		claimTarget: claimTarget,
		claimFormat: nil, // Will be set for CUSTOM target
		required:    true,
		createdAt:   fixedTime,
		updatedAt:   fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return poolprovider.NewClaimDefinition(
		builder.claimKey,
		builder.claimTarget,
		builder.claimFormat,
		builder.createdAt,
		builder.updatedAt,
	)
}

type ClaimDefinitionOption func(*claimDefinitionBuilder)

type claimDefinitionBuilder struct {
	claimKey    poolprovider.ClaimKey
	claimTarget poolprovider.ClaimTarget
	claimFormat *poolprovider.ClaimFormat
	required    bool
	createdAt   time.Time
	updatedAt   time.Time
}

func WithClaimKey(claimKey poolprovider.ClaimKey) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.claimKey = claimKey
	}
}

func WithClaimTarget(claimTarget poolprovider.ClaimTarget) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.claimTarget = claimTarget
	}
}

func WithClaimFormat(claimFormat poolprovider.ClaimFormat) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.claimFormat = &claimFormat
	}
}

func WithNoClaimFormat() ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.claimFormat = nil
	}
}

func WithClaimRequired(required bool) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.required = required
	}
}

func WithClaimCreatedAt(createdAt time.Time) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.createdAt = createdAt
	}
}

func WithClaimUpdatedAt(updatedAt time.Time) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithClaimTimestamps(createdAt, updatedAt time.Time) ClaimDefinitionOption {
	return func(b *claimDefinitionBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}
