package signingkey

import (
	"fmt"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/domain/signingkey"
)

// toDomain converts an ent.SigningKey to a domain signingkey.SigningKey
func toDomain(k *ent.SigningKey) (*signingkey.SigningKey, error) {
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
