package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type TokenPolicyInternalID string

func (i TokenPolicyInternalID) String() string {
	return string(i)
}

type TokenPolicyID string

func (tp TokenPolicyID) String() string {
	return string(tp)
}

type TokenPolicyName string

func (tp TokenPolicyName) String() string {
	return string(tp)
}

type TokenType string

func (tt TokenType) String() string {
	return string(tt)
}

const (
	TokenTypeAccess  TokenType = "ACCESS"
	TokenTypeRefresh TokenType = "REFRESH"
	TokenTypeID      TokenType = "ID"
)

func (tt TokenType) Values() []string {
	return []string{
		string(TokenTypeAccess),
		string(TokenTypeID),
		string(TokenTypeRefresh),
	}
}

type Audience string

func (a Audience) String() string {
	return string(a)
}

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
