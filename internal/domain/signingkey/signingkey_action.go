package signingkey

import "time"

// Rotate marks this key as rotated and sets the grace period expiry.
// The key will remain valid for verification until the grace period ends.
func (s *SigningKey) Rotate(gracePeriod time.Duration) {
	now := time.Now()
	s.status = KeyStatusRotated
	s.rotatedAt = &now
	expiresAt := now.Add(gracePeriod)
	s.expiresAt = &expiresAt
	s.updatedAt = now
}

// Revoke immediately invalidates this key.
// The key will no longer be usable for signing or verification.
func (s *SigningKey) Revoke() {
	now := time.Now()
	s.status = KeyStatusRevoked
	s.updatedAt = now
}
