package rand

import (
	"crypto/rand"

	"github.com/google/uuid"
	randport "github.com/mandacode-com/mandacode-idp/internal/port/rand"
	"github.com/oklog/ulid/v2"
)

// generator implements randport.Generator using crypto/rand.
type generator struct{}

// NewGenerator creates a new random generator.
func NewGenerator() randport.Generator {
	return &generator{}
}

// GenerateUUID creates and returns a new UUID v4 as a string.
func (g *generator) GenerateUUID() (string, error) {
	id, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return id.String(), nil
}

// GenerateULID creates and returns a new ULID as a string.
func (g *generator) GenerateULID() (string, error) {
	id := ulid.Make()
	return id.String(), nil
}

// GenerateRandomString creates a random alphanumeric string of the specified length.
func (g *generator) GenerateRandomString(length int) (string, error) {
	if length <= 0 {
		return "", nil
	}

	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	bytes := make([]byte, length)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	for i := range bytes {
		bytes[i] = charset[bytes[i]%byte(len(charset))]
	}

	return string(bytes), nil
}
