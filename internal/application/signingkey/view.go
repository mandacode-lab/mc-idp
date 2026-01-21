package signingkey

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type SigningKeyView struct {
	ID        string
	PoolID    string
	Algorithm string
	Status    string
	RotatedAt *time.Time
	ExpiresAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSigningKeyFromDomain(k *signingkey.SigningKey) SigningKeyView {
	var expiresAt *time.Time
	if k.ExpiresAt() != nil {
		expCopy := *k.ExpiresAt()
		expiresAt = &expCopy
	}

	var rotatedAt *time.Time
	if k.RotatedAt() != nil {
		rotCopy := *k.RotatedAt()
		rotatedAt = &rotCopy
	}

	return SigningKeyView{
		ID:        string(k.ID()),
		PoolID:    string(k.PoolID()),
		Algorithm: string(k.Algorithm()),
		Status:    string(k.Status()),
		RotatedAt: rotatedAt,
		ExpiresAt: expiresAt,
		CreatedAt: k.CreatedAt(),
		UpdatedAt: k.UpdatedAt(),
	}
}

func NewSigningKeySliceFromDomain(keys []*signingkey.SigningKey) []SigningKeyView {
	views := make([]SigningKeyView, len(keys))
	for i, k := range keys {
		views[i] = NewSigningKeyFromDomain(k)
	}
	return views
}
