package signingkey

import (
	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// toDomain converts an ent.SigningKey to a domain signingkey.SigningKey
func toDomain(k *ent.SigningKey) *signingkey.SigningKey {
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

func newSigningKeyInternalID(id int64) *signingkey.SigningKeyInternalID {
	kid := signingkey.SigningKeyInternalID(id)
	return &kid
}
