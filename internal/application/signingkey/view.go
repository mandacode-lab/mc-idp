package signingkey

import (
	"time"

	"github.com/mandacode-com/mandacode-idp/internal/domain/signingkey"
)

type SigningKeyView struct {
	KID       string
	Algorithm string
	CreatedAt time.Time
}

func NewSigningKeyFromDomain(k *signingkey.SigningKey) SigningKeyView {
	return SigningKeyView{
		KID:       k.KID().String(),
		Algorithm: k.Algorithm().String(),
		CreatedAt: k.CreatedAt(),
	}
}

func NewSigningKeySliceFromDomain(keys []*signingkey.SigningKey) []SigningKeyView {
	views := make([]SigningKeyView, len(keys))
	for i, k := range keys {
		views[i] = NewSigningKeyFromDomain(k)
	}
	return views
}
