package signingkey

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// toDomain converts an ent.SigningKey to a domain signingkey.SigningKey.
func toDomain(e *ent.SigningKey) *signingkey.SigningKey {
	if e == nil {
		return nil
	}

	return signingkey.NewSigningKey(
		signingkey.SigningKeyInternalID(e.ID),
		signingkey.KeyID(e.KeyID),
		e.Algorithm,
		e.Status,
		signingkey.EncryptedSecret(e.EncryptedSecret),
		nil, // public key - not currently stored
		e.RotatedAt,
		e.ExpiresAt,
		e.CreatedAt,
		e.UpdatedAt,
	)
}

// toDomainList converts a slice of ent.SigningKey to domain signing keys.
func toDomainList(entities []*ent.SigningKey) []*signingkey.SigningKey {
	result := make([]*signingkey.SigningKey, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
