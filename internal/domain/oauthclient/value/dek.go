package value

import (
	"errors"
	"time"
)

var ErrInvalidDEK = errors.New("invalid DEK")

type DEK struct {
	wrapped   []byte
	nonce     []byte
	rotatedAt time.Time
}

func NewDEK(wrapped, nonce []byte, rotatedAt time.Time) (DEK, error) {
	if len(wrapped) == 0 || len(nonce) == 0 {
		return DEK{}, ErrInvalidDEK
	}
	return DEK{
		wrapped:   wrapped,
		nonce:     nonce,
		rotatedAt: rotatedAt,
	}, nil
}

func (d DEK) Wrapped() []byte {
	return d.wrapped
}

func (d DEK) Nonce() []byte {
	return d.nonce
}

func (d DEK) RotatedAt() time.Time {
	return d.rotatedAt
}
