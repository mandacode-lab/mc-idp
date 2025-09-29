package random

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

// CryptoStringGenerator provides cryptographically secure random strings
type CryptoStringGenerator struct {
	defaultSize int
}

// NewCryptoStringGenerator creates a new crypto string generator
func NewCryptoStringGenerator(defaultSize int) out.StrRandGen {
	if defaultSize <= 0 {
		defaultSize = 32 // default 32 bytes (will produce ~43 base64 characters)
	}
	return &CryptoStringGenerator{
		defaultSize: defaultSize,
	}
}

// Generate generates a random string with the default byte size
func (c *CryptoStringGenerator) Generate(ctx context.Context) (string, error) {
	return c.GenerateN(ctx, c.defaultSize)
}

// GenerateN generates a random string from n random bytes (base64 encoded)
func (c *CryptoStringGenerator) GenerateN(ctx context.Context, n int) (string, error) {
	if n <= 0 {
		return "", nil
	}

	bytes := make([]byte, n)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}

	// Use URL-safe base64 encoding without padding for cleaner strings
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}
