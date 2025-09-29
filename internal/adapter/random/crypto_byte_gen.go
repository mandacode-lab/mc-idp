package random

import (
	"context"
	"crypto/rand"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

// CryptoByteGenerator provides cryptographically secure random bytes
type CryptoByteGenerator struct {
	defaultSize int
}

// NewCryptoByteGenerator creates a new crypto byte generator
func NewCryptoByteGenerator(defaultSize int) out.ByteRandGen {
	if defaultSize <= 0 {
		defaultSize = 32 // default 32 bytes (256 bits)
	}
	return &CryptoByteGenerator{
		defaultSize: defaultSize,
	}
}

// Generate generates random bytes with the default size
func (c *CryptoByteGenerator) Generate(ctx context.Context) ([]byte, error) {
	return c.GenerateN(ctx, c.defaultSize)
}

// GenerateN generates n random bytes
func (c *CryptoByteGenerator) GenerateN(ctx context.Context, n int) ([]byte, error) {
	if n <= 0 {
		return nil, nil
	}

	bytes := make([]byte, n)
	_, err := rand.Read(bytes)
	if err != nil {
		return nil, err
	}
	return bytes, nil
}
