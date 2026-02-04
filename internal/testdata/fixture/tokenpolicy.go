package fixture

import (
	"time"

	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
)

var (
	DefaultTestTokenPolicyInternalID tokenpolicy.TokenPolicyInternalID
	DefaultTestTokenPolicyID        tokenpolicy.TokenPolicyID
	DefaultTestTokenPolicyName      tokenpolicy.TokenPolicyName
	DefaultTestTokenType            tokenpolicy.TokenType
	DefaultTestTokenAudiences       []tokenpolicy.Audience
	DefaultTestTokenDuration        time.Duration
	DefaultTestCurrentKeyID         signingkey.KeyID
)

func init() {
	var err error
	DefaultTestTokenPolicyInternalID, err = tokenpolicy.NewTokenPolicyInternalID(1)
	if err != nil {
		panic(err)
	}
	DefaultTestTokenPolicyID, err = tokenpolicy.NewTokenPolicyID("test-token-policy-id-123")
	if err != nil {
		panic(err)
	}
	DefaultTestTokenPolicyName, err = tokenpolicy.NewTokenPolicyName("test-token-policy")
	if err != nil {
		panic(err)
	}
	DefaultTestTokenType, err = tokenpolicy.NewTokenType("ACCESS")
	if err != nil {
		panic(err)
	}
	audience1, _ := tokenpolicy.NewAudience("https://test.app1.com")
	audience2, _ := tokenpolicy.NewAudience("https://test.app2.com")
	DefaultTestTokenAudiences = []tokenpolicy.Audience{audience1, audience2}
	DefaultTestTokenDuration = 1 * time.Hour
	DefaultTestCurrentKeyID, err = signingkey.NewKeyID("test-key-id-123")
	if err != nil {
		panic(err)
	}
}

type TokenPolicyOption func(*tokenPolicyBuilder)

type tokenPolicyBuilder struct {
	id           *tokenpolicy.TokenPolicyInternalID
	policyID     tokenpolicy.TokenPolicyID
	poolID       pool.PoolInternalID
	name         tokenpolicy.TokenPolicyName
	tokenType    tokenpolicy.TokenType
	audiences    []tokenpolicy.Audience
	duration     time.Duration
	currentKeyID signingkey.KeyID
	createdAt    time.Time
	updatedAt    time.Time
}

func TokenPolicy(opts ...TokenPolicyOption) *tokenpolicy.TokenPolicy {
	builder := &tokenPolicyBuilder{
		id:           &DefaultTestTokenPolicyInternalID,
		policyID:     DefaultTestTokenPolicyID,
		poolID:       DefaultTestPoolInternalID,
		name:         DefaultTestTokenPolicyName,
		tokenType:    DefaultTestTokenType,
		audiences:    DefaultTestTokenAudiences,
		duration:     DefaultTestTokenDuration,
		currentKeyID: DefaultTestCurrentKeyID,
		createdAt:    fixedTime,
		updatedAt:    fixedTime,
	}

	for _, opt := range opts {
		opt(builder)
	}

	return tokenpolicy.NewTokenPolicy(
		builder.id,
		builder.policyID,
		builder.poolID,
		builder.name,
		builder.tokenType,
		builder.audiences,
		builder.duration,
		builder.currentKeyID,
		builder.createdAt,
		builder.updatedAt,
	)
}

// TokenPolicy Options

func WithTokenPolicyInternalID(id tokenpolicy.TokenPolicyInternalID) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.id = &id
	}
}

func WithNoTokenPolicyInternalID() TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.id = nil
	}
}

func WithTokenPolicyID(policyID tokenpolicy.TokenPolicyID) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.policyID = policyID
	}
}

func WithTokenPolicyPoolID(poolID pool.PoolInternalID) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.poolID = poolID
	}
}

func WithTokenPolicyName(name tokenpolicy.TokenPolicyName) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.name = name
	}
}

func WithTokenType(tokenType tokenpolicy.TokenType) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.tokenType = tokenType
	}
}

func WithTokenPolicyAudiences(audiences []tokenpolicy.Audience) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.audiences = audiences
	}
}

func WithTokenPolicyDuration(duration time.Duration) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.duration = duration
	}
}

func WithCurrentKeyID(keyID signingkey.KeyID) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.currentKeyID = keyID
	}
}

func WithTokenPolicyCreatedAt(createdAt time.Time) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.createdAt = createdAt
	}
}

func WithTokenPolicyUpdatedAt(updatedAt time.Time) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.updatedAt = updatedAt
	}
}

func WithTokenPolicyTimestamps(createdAt, updatedAt time.Time) TokenPolicyOption {
	return func(b *tokenPolicyBuilder) {
		b.createdAt = createdAt
		b.updatedAt = updatedAt
	}
}
