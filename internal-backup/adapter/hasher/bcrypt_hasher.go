package hasher

import (
	"context"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
	"golang.org/x/crypto/bcrypt"
)

type BcryptHasher struct {
	cost int
}

func NewBcryptHasher(cost int) out.Hasher {
	if cost == 0 {
		cost = bcrypt.DefaultCost
	}
	return &BcryptHasher{cost: cost}
}

func (h *BcryptHasher) Hash(ctx context.Context, data []byte) ([]byte, error) {
	return bcrypt.GenerateFromPassword(data, h.cost)
}

func (h *BcryptHasher) Compare(ctx context.Context, hash, data []byte) error {
	return bcrypt.CompareHashAndPassword(hash, data)
}
