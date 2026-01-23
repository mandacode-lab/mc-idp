package signingkey

import (
	"time"
)

// SigningKey represents a JWT signing key with metadata stored in DB.
// Actual key material is stored in AWS Secrets Manager.
type SigningKey struct {
	id        SigningKeyInternalID
	kid       KeyID
	algorithm KeyAlgorithm
	status    KeyStatus
	secret    EncryptedSecret
	public    *PublicKey
	rotatedAt *time.Time // When this key was rotated (nil if active)
	expiresAt *time.Time // When grace period ends (nil if active or no expiry)
	createdAt time.Time
	updatedAt time.Time
}

func NewSigningKey(
	internalID SigningKeyInternalID,
	kid KeyID,
	algorithm KeyAlgorithm,
	status KeyStatus,
	secret EncryptedSecret,
	public *PublicKey,
	rotatedAt *time.Time,
	expiresAt *time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) *SigningKey {
	return &SigningKey{
		id:        internalID,
		kid:       kid,
		algorithm: algorithm,
		status:    status,
		secret:    secret,
		public:    public,
		rotatedAt: rotatedAt,
		expiresAt: expiresAt,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getters
func (s *SigningKey) InternalID() SigningKeyInternalID { return s.id }
func (s *SigningKey) KID() KeyID                       { return s.kid }
func (s *SigningKey) Algorithm() KeyAlgorithm          { return s.algorithm }
func (s *SigningKey) Status() KeyStatus                { return s.status }
func (s *SigningKey) Secret() EncryptedSecret          { return s.secret }
func (s *SigningKey) Public() *PublicKey               { return s.public }
func (s *SigningKey) RotatedAt() *time.Time            { return s.rotatedAt }
func (s *SigningKey) ExpiresAt() *time.Time            { return s.expiresAt }
func (s *SigningKey) CreatedAt() time.Time             { return s.createdAt }
func (s *SigningKey) UpdatedAt() time.Time             { return s.updatedAt }
