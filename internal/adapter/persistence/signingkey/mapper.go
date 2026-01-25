package signingkey

import (
	"errors"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

// toDomain converts an ent.SigningKey to a domain signingkey.SigningKey.
func toDomain(e *ent.SigningKey) (*signingkey.SigningKey, error) {
	if e == nil {
		return nil, errors.New("signing key entity is nil")
	}

	internalID, err := signingkey.NewSigningKeyInternalID(e.ID)
	if err != nil {
		return nil, err
	}

	keyID, err := signingkey.NewKeyID(e.KeyID)
	if err != nil {
		return nil, err
	}

	algorithm, err := signingkey.NewKeyAlgorithm(e.Algorithm.String())
	if err != nil {
		return nil, err
	}

	encryptedSecret, err := signingkey.NewEncryptedSecret(e.EncryptedSecret)
	if err != nil {
		return nil, err
	}

	var publicKey *signingkey.PublicKey
	if e.PublicKey != nil {
		pk, err := signingkey.NewPublicKey(*e.PublicKey)
		if err != nil {
			return nil, err
		}
		publicKey = &pk
	}

	return signingkey.NewSigningKey(
		internalID,
		keyID,
		algorithm,
		encryptedSecret,
		publicKey,
		e.CreatedAt,
	), nil
}

// toDomainList converts a slice of ent.SigningKey to domain signing keys.
func toDomainList(entities []*ent.SigningKey) ([]*signingkey.SigningKey, error) {
	result := make([]*signingkey.SigningKey, len(entities))
	for i, e := range entities {
		sk, err := toDomain(e)
		if err != nil {
			return nil, err
		}
		result[i] = sk
	}
	return result, nil
}
