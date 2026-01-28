package tokenpolicy

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
	"github.com/mandacode-com/mandacode-idp/internal/domain/tokenpolicy"
	repo "github.com/mandacode-com/mandacode-idp/internal/port/repo"
)

// toDomain converts an ent.TokenPolicy to a domain tokenpolicy.TokenPolicy
func toDomain(tp *ent.TokenPolicy) *tokenpolicy.TokenPolicy {
	if tp == nil {
		return nil
	}

	audiences := make([]tokenpolicy.Audience, len(tp.Audiences))
	for i, a := range tp.Audiences {
		audiences[i] = tokenpolicy.Audience(a)
	}

	// Get current key ID from edge or field
	var currentKeyID signingkey.KeyID
	if tp.Edges.CurrentSigningKey != nil {
		currentKeyID = signingkey.KeyID(tp.Edges.CurrentSigningKey.KeyID)
	} else {
		// Fallback to empty key ID if no signing key is set
		currentKeyID = signingkey.KeyID("")
	}

	return tokenpolicy.NewTokenPolicy(
		newTokenPolicyInternalID(tp.ID),
		tokenpolicy.TokenPolicyID(tp.PolicyID),
		pool.PoolInternalID(tp.PoolID),
		tokenpolicy.TokenPolicyName(tp.Name),
		tp.TokenType,
		audiences,
		time.Duration(tp.Duration),
		currentKeyID,
		tp.CreatedAt,
		tp.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.TokenPolicy to a slice of domain tokenpolicy.TokenPolicy
func toDomainList(policies []*ent.TokenPolicy) []*tokenpolicy.TokenPolicy {
	result := make([]*tokenpolicy.TokenPolicy, len(policies))
	for i, tp := range policies {
		result[i] = toDomain(tp)
	}
	return result
}

// toFullDomain converts an ent.TokenPolicy with edges to a FullTokenPolicy
func toFullDomain(tp *ent.TokenPolicy) *repo.FullTokenPolicy {
	if tp == nil {
		return nil
	}

	var currentSigningKey *signingkey.SigningKey
	if tp.Edges.CurrentSigningKey != nil {
		currentSigningKey = signingKeyToDomain(tp.Edges.CurrentSigningKey)
	}

	return &repo.FullTokenPolicy{
		TokenPolicy:       toDomain(tp),
		CurrentSigningKey: currentSigningKey,
	}
}

// signingKeyToDomain converts an ent.SigningKey to a domain signingkey.SigningKey
func signingKeyToDomain(k *ent.SigningKey) *signingkey.SigningKey {
	if k == nil {
		return nil
	}

	var publicKey *signingkey.PublicKey
	if k.PublicKey != nil {
		pk := signingkey.PublicKey(*k.PublicKey)
		publicKey = &pk
	}

	return signingkey.NewSigningKey(
		newSigningKeyInternalID(k.ID),
		signingkey.KeyID(k.KeyID),
		k.Algorithm,
		signingkey.EncryptedSecret(k.EncryptedSecret),
		publicKey,
		k.CreatedAt,
	)
}

func newTokenPolicyInternalID(id int64) *tokenpolicy.TokenPolicyInternalID {
	tid := tokenpolicy.TokenPolicyInternalID(id)
	return &tid
}

func newSigningKeyInternalID(id int64) *signingkey.SigningKeyInternalID {
	kid := signingkey.SigningKeyInternalID(id)
	return &kid
}

func audienceToStringList(audiences []tokenpolicy.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}
