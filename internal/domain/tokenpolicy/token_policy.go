package tokenpolicy

import (
	"errors"
	"slices"
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type TokenPolicy struct {
	id           *TokenPolicyInternalID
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
	id *TokenPolicyInternalID,
	policyID TokenPolicyID,
	poolID pool.PoolInternalID,
	name TokenPolicyName,
	tokenType TokenType,
	audiences []Audience,
	duration time.Duration,
	currentKeyID signingkey.KeyID,
	createdAt time.Time,
	updatedAt time.Time,
) *TokenPolicy {
	return &TokenPolicy{
		id:           id,
		policyID:     policyID,
		poolID:       poolID,
		name:         name,
		tokenType:    tokenType,
		audiences:    audiences,
		duration:     duration,
		currentKeyID: currentKeyID,
		createdAt:    createdAt,
		updatedAt:    updatedAt,
	}
}

// Getters
func (p *TokenPolicy) ID() *TokenPolicyInternalID     { return p.id }
func (p *TokenPolicy) PolicyID() TokenPolicyID        { return p.policyID }
func (p *TokenPolicy) Name() TokenPolicyName          { return p.name }
func (p *TokenPolicy) PoolID() pool.PoolInternalID    { return p.poolID }
func (p *TokenPolicy) TokenType() TokenType           { return p.tokenType }
func (p *TokenPolicy) Audiences() []Audience          { return p.audiences }
func (p *TokenPolicy) Duration() time.Duration        { return p.duration }
func (p *TokenPolicy) CurrentKeyID() signingkey.KeyID { return p.currentKeyID }
func (p *TokenPolicy) CreatedAt() time.Time           { return p.createdAt }
func (p *TokenPolicy) UpdatedAt() time.Time           { return p.updatedAt }

// Types
type TokenPolicyInternalID int64

func (i TokenPolicyInternalID) Int64() int64 {
	return int64(i)
}

func NewTokenPolicyInternalID(value int64) (TokenPolicyInternalID, error) {
	if value <= 0 {
		return 0, errors.New("token policy internal ID must be positive")
	}
	return TokenPolicyInternalID(value), nil
}

type TokenPolicyID string

func (tp TokenPolicyID) String() string {
	return string(tp)
}

func NewTokenPolicyID(value string) (TokenPolicyID, error) {
	if value == "" {
		return "", errors.New("token policy ID cannot be empty")
	}
	return TokenPolicyID(value), nil
}

type TokenPolicyName string

func (tp TokenPolicyName) String() string {
	return string(tp)
}

func NewTokenPolicyName(value string) (TokenPolicyName, error) {
	if value == "" {
		return "", errors.New("token policy name cannot be empty")
	}
	return TokenPolicyName(value), nil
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

func NewTokenType(value string) (TokenType, error) {
	if value == "" {
		return "", errors.New("token type cannot be empty")
	}
	tokenType := TokenType(value)
	if !slices.Contains(tokenType.Values(), value) {
		return "", errors.New("invalid token type: " + value)
	}
	return tokenType, nil
}

type Audience string

func (a Audience) String() string {
	return string(a)
}

func NewAudience(value string) (Audience, error) {
	if value == "" {
		return "", errors.New("audience cannot be empty")
	}
	return Audience(value), nil
}
