package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type TokenPolicy struct {
	id           TokenPolicyInternalID
	policyID     TokenPolicyID
	name         TokenPolicyName
	poolID       pool.PoolInternalID
	tokenType    TokenType
	audiences    []Audience
	duration     time.Duration
	currentKeyID signingkey.KeyID
	createdAt    time.Time
	updatedAt    time.Time
}

func NewTokenPolicy(
	internalID TokenPolicyInternalID,
	policyID TokenPolicyID,
	poolID pool.PoolInternalID,
	name TokenPolicyName,
	tokenType TokenType,
	audiences []Audience,
	duration time.Duration,
	createdAt time.Time,
	updatedAt time.Time,
) *TokenPolicy {
	return &TokenPolicy{
		id:        internalID,
		policyID:  policyID,
		poolID:    poolID,
		name:      name,
		tokenType: tokenType,
		audiences: audiences,
		duration:  duration,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getters
func (p *TokenPolicy) InternalID() TokenPolicyInternalID { return p.id }
func (p *TokenPolicy) PolicyID() TokenPolicyID           { return p.policyID }
func (p *TokenPolicy) Name() TokenPolicyName             { return p.name }
func (p *TokenPolicy) PoolID() pool.PoolInternalID       { return p.poolID }
func (p *TokenPolicy) TokenType() TokenType              { return p.tokenType }
func (p *TokenPolicy) Audiences() []Audience             { return p.audiences }
func (p *TokenPolicy) Duration() time.Duration           { return p.duration }
func (p *TokenPolicy) CurrentKeyID() signingkey.KeyID    { return p.currentKeyID }
func (p *TokenPolicy) CreatedAt() time.Time              { return p.createdAt }
func (p *TokenPolicy) UpdatedAt() time.Time              { return p.updatedAt }
