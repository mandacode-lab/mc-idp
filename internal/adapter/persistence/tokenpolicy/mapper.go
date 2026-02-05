package tokenpolicy

import (
	"fmt"
	"time"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/pool"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
	"github.com/mandacode-lab/mc-idp/internal/domain/tokenpolicy"
	repo "github.com/mandacode-lab/mc-idp/internal/port/repo"
)

// toDomain converts an ent.TokenPolicy to a domain tokenpolicy.TokenPolicy
func toDomain(tp *ent.TokenPolicy) (*tokenpolicy.TokenPolicy, error) {
	if tp == nil {
		return nil, fmt.Errorf("token policy entity is nil")
	}

	internalID, err := tokenpolicy.NewTokenPolicyInternalID(tp.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid token policy id: %w", err)
	}

	policyID, err := tokenpolicy.NewTokenPolicyID(tp.PolicyID)
	if err != nil {
		return nil, fmt.Errorf("invalid policy_id: %w", err)
	}

	poolID, err := pool.NewPoolInternalID(tp.PoolID)
	if err != nil {
		return nil, fmt.Errorf("invalid pool_id: %w", err)
	}

	name, err := tokenpolicy.NewTokenPolicyName(tp.Name)
	if err != nil {
		return nil, fmt.Errorf("invalid token policy name: %w", err)
	}

	audiences := make([]tokenpolicy.Audience, len(tp.Audiences))
	for i, a := range tp.Audiences {
		aud, err := tokenpolicy.NewAudience(a)
		if err != nil {
			return nil, fmt.Errorf("invalid audience '%s': %w", a, err)
		}
		audiences[i] = aud
	}

	// Get current key ID from edge or field
	var currentKeyID signingkey.KeyID
	if tp.Edges.CurrentSigningKey != nil {
		currentKeyID, err = signingkey.NewKeyID(tp.Edges.CurrentSigningKey.KeyID)
		if err != nil {
			return nil, fmt.Errorf("invalid current signing key id: %w", err)
		}
	}

	return tokenpolicy.NewTokenPolicy(
		&internalID,
		policyID,
		poolID,
		name,
		tp.TokenType,
		audiences,
		time.Duration(tp.Duration),
		currentKeyID,
		tp.CreatedAt,
		tp.UpdatedAt,
	), nil
}

// toDomainList converts a slice of ent.TokenPolicy to a slice of domain tokenpolicy.TokenPolicy
func toDomainList(policies []*ent.TokenPolicy) ([]*tokenpolicy.TokenPolicy, error) {
	result := make([]*tokenpolicy.TokenPolicy, 0, len(policies))
	for _, tp := range policies {
		domain, err := toDomain(tp)
		if err != nil {
			return nil, err
		}
		result = append(result, domain)
	}
	return result, nil
}

// toFullDomain converts an ent.TokenPolicy with edges to a FullTokenPolicy
func toFullDomain(tp *ent.TokenPolicy) (*repo.FullTokenPolicy, error) {
	if tp == nil {
		return nil, fmt.Errorf("token policy entity is nil")
	}

	domainTP, err := toDomain(tp)
	if err != nil {
		return nil, err
	}

	var currentSigningKey *signingkey.SigningKey
	if tp.Edges.CurrentSigningKey != nil {
		currentSigningKey, err = signingKeyToDomain(tp.Edges.CurrentSigningKey)
		if err != nil {
			return nil, fmt.Errorf("invalid current signing key: %w", err)
		}
	}

	return &repo.FullTokenPolicy{
		TokenPolicy:       domainTP,
		CurrentSigningKey: currentSigningKey,
	}, nil
}

// signingKeyToDomain converts an ent.SigningKey to a domain signingkey.SigningKey
func signingKeyToDomain(k *ent.SigningKey) (*signingkey.SigningKey, error) {
	if k == nil {
		return nil, fmt.Errorf("signing key entity is nil")
	}

	internalID, err := signingkey.NewSigningKeyInternalID(k.ID)
	if err != nil {
		return nil, fmt.Errorf("invalid signing key id: %w", err)
	}

	keyID, err := signingkey.NewKeyID(k.KeyID)
	if err != nil {
		return nil, fmt.Errorf("invalid key_id: %w", err)
	}

	encryptedSecret, err := signingkey.NewEncryptedSecret(k.EncryptedSecret)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted secret: %w", err)
	}

	var publicKey *signingkey.PublicKey
	if k.PublicKey != nil {
		pk := signingkey.PublicKey(*k.PublicKey)
		publicKey = &pk
	}

	return signingkey.NewSigningKey(
		&internalID,
		keyID,
		k.Algorithm,
		encryptedSecret,
		publicKey,
		k.KeyFormat,
		k.CreatedAt,
	), nil
}

func audienceToStringList(audiences []tokenpolicy.Audience) []string {
	result := make([]string, len(audiences))
	for i, a := range audiences {
		result[i] = string(a)
	}
	return result
}
