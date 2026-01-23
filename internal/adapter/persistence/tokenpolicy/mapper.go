package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	domainpolicy "github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

// toDomain converts an ent.TokenPolicy to a domain tokenpolicy.TokenPolicy.
func toDomain(e *ent.TokenPolicy) *domainpolicy.TokenPolicy {
	if e == nil {
		return nil
	}

	audiences := make([]domainpolicy.Audience, len(e.Audiences))
	for i, a := range e.Audiences {
		audiences[i] = domainpolicy.Audience(a)
	}

	return domainpolicy.NewTokenPolicy(
		domainpolicy.TokenPolicyInternalID(e.ID),
		domainpolicy.TokenPolicyID(e.PolicyID),
		pool.PoolInternalID(e.PoolID),
		domainpolicy.TokenPolicyName(e.Name),
		domainpolicy.TokenType(e.TokenType),
		audiences,
		time.Duration(e.Duration),
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.TokenPolicy to domain token policies.
func toDomainList(entities []*ent.TokenPolicy) []*domainpolicy.TokenPolicy {
	result := make([]*domainpolicy.TokenPolicy, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []domainpolicy.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}
