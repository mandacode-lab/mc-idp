package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type TokenPolicy struct {
	id           TokenPolicyID
	name         TokenPolicyName
	poolID       pool.PoolID
	tokenType    TokenType
	audiences    []Audience
	duration     time.Duration
	currentKeyID signingkey.KeyID
	createdAt    time.Time
	updatedAt    time.Time
}

func NewTokenPolicy(
	id TokenPolicyID,
	name TokenPolicyName,
	tokenType TokenType,
	audiences []Audience,
	duration time.Duration,
	createdAt time.Time,
	updatedAt time.Time,
) *TokenPolicy {
	return &TokenPolicy{
		id:        id,
		name:      name,
		tokenType: tokenType,
		audiences: audiences,
		duration:  duration,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}
