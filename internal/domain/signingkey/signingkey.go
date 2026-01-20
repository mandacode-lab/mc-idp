package signingkey

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

// SigningKey represents a JWT signing key with metadata stored in DB.
// Actual key material is stored in AWS Secrets Manager.
type SigningKey struct {
	id        KeyID
	poolID    pool.PoolID
	algorithm KeyAlgorithm
	status    KeyStatus
	secret    EncryptedSecret
	rotatedAt *time.Time // When this key was rotated (nil if active)
	expiresAt *time.Time // When grace period ends (nil if active or no expiry)
	createdAt time.Time
	updatedAt time.Time
}

func NewSigningKey(
	id KeyID,
	poolID pool.PoolID,
	algorithm KeyAlgorithm,
	status KeyStatus,
	secret EncryptedSecret,
	rotatedAt *time.Time,
	expiresAt *time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) *SigningKey {
	return &SigningKey{
		id:        id,
		poolID:    poolID,
		algorithm: algorithm,
		status:    status,
		secret:    secret,
		rotatedAt: rotatedAt,
		expiresAt: expiresAt,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

// Getters
func (s *SigningKey) ID() KeyID               { return s.id }
func (s *SigningKey) PoolID() pool.PoolID     { return s.poolID }
func (s *SigningKey) Algorithm() KeyAlgorithm { return s.algorithm }
func (s *SigningKey) Status() KeyStatus       { return s.status }
func (s *SigningKey) Secret() EncryptedSecret { return s.secret }
func (s *SigningKey) RotatedAt() *time.Time   { return s.rotatedAt }
func (s *SigningKey) ExpiresAt() *time.Time   { return s.expiresAt }
func (s *SigningKey) CreatedAt() time.Time    { return s.createdAt }
func (s *SigningKey) UpdatedAt() time.Time    { return s.updatedAt }

// IsExpired checks if the key's grace period has ended
func (s *SigningKey) IsExpired() bool {
	if s.expiresAt == nil {
		return false
	}
	return time.Now().After(*s.expiresAt)
}

// CanSign returns true if this key can be used for signing new tokens
func (s *SigningKey) CanSign() bool {
	return s.status == KeyStatusActive
}

// CanVerify returns true if this key can be used for token verification
func (s *SigningKey) CanVerify() bool {
	return s.status == KeyStatusActive ||
		(s.status == KeyStatusRotated && !s.IsExpired())
}
