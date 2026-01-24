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

// toDomainList converts a slice of ent.SigningKey to domain signing keys.
func toDomainList(entities []*ent.SigningKey) []*signingkey.SigningKey {
	result := make([]*signingkey.SigningKey, len(entities))
	for i, e := range entities {
		result[i] = toDomain(e)
	}
	return result
}
