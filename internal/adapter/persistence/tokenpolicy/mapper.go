package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
)

// toDomain converts an ent.TokenPolicy to a domain tokenpolicy.TokenPolicy.
func toDomain(e *ent.TokenPolicy) *tokenpolicy.TokenPolicy {
	if e == nil {
		return nil
	}

	audiences := make([]tokenpolicy.Audience, len(e.Audiences))
	for i, a := range e.Audiences {
		aud, err := tokenpolicy.NewAudience(a)
		if err != nil {
			// This shouldn't happen if data is valid
			aud = tokenpolicy.Audience(a)
		}
		audiences[i] = aud
	}

	return tokenpolicy.NewTokenPolicy(
		tokenpolicy.TokenPolicyInternalID(e.ID),
		tokenpolicy.TokenPolicyID(e.PolicyID),
		pool.PoolInternalID(e.PoolID),
		tokenpolicy.TokenPolicyName(e.Name),
		tokenpolicy.TokenType(e.TokenType),
		audiences,
		time.Duration(e.Duration),
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.TokenPolicy to domain token policies.
func toDomainList(entities []*ent.TokenPolicy) []*tokenpolicy.TokenPolicy {
	result := make([]*tokenpolicy.TokenPolicy, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}

// audiencesToStrings converts domain audiences to string slice.
func audiencesToStrings(audiences []tokenpolicy.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = a.String()
	}
	return result
}

// toDomainSigningKey converts an ent.SigningKey to a domain signingkey.SigningKey.
func toDomainSigningKey(e *ent.SigningKey) *signingkey.SigningKey {
	if e == nil {
		return nil
	}

	var publicKey *signingkey.PublicKey
	if e.PublicKey != nil {
		pk := signingkey.PublicKey(*e.PublicKey)
		publicKey = &pk
	}

	return signingkey.NewSigningKey(
		signingkey.SigningKeyInternalID(e.ID),
		signingkey.KeyID(e.KeyID),
		e.Algorithm,
		signingkey.EncryptedSecret(e.EncryptedSecret),
		publicKey,
		e.CreatedAt,
	)
}
