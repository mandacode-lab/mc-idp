package signingkey

import (
	"time"
)

// SigningKey represents a JWT signing key.
type SigningKey struct {
	id        SigningKeyInternalID
	kid       KeyID
	algorithm KeyAlgorithm
	secret    EncryptedSecret
	public    *PublicKey
	createdAt time.Time
}

func NewSigningKey(
	internalID SigningKeyInternalID,
	kid KeyID,
	algorithm KeyAlgorithm,
	secret EncryptedSecret,
	public *PublicKey,
	createdAt time.Time,
) *SigningKey {
	return &SigningKey{
		id:        internalID,
		kid:       kid,
		algorithm: algorithm,
		secret:    secret,
		public:    public,
		createdAt: createdAt,
	}
}

// Getters
func (s *SigningKey) InternalID() SigningKeyInternalID { return s.id }
func (s *SigningKey) KID() KeyID                       { return s.kid }
func (s *SigningKey) Algorithm() KeyAlgorithm          { return s.algorithm }
func (s *SigningKey) Secret() EncryptedSecret          { return s.secret }
func (s *SigningKey) Public() *PublicKey               { return s.public }
func (s *SigningKey) CreatedAt() time.Time             { return s.createdAt }
