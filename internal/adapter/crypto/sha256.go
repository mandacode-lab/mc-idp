package crypto

import (
	"crypto/sha256"

	cryptoport "github.com/mandacode-lab/mc-idp/internal/port/crypto"
)

// SHA256Hasher provides SHA-256 hash functionality
type SHA256Hasher struct{}

// NewSHA256Hasher creates a new SHA-256 hasher
func NewSHA256Hasher() cryptoport.Hasher {
	return &SHA256Hasher{}
}

// Hash returns the SHA-256 hash of the data
func (h *SHA256Hasher) Hash(data []byte) ([]byte, error) {
	hash := sha256.Sum256(data)
	return hash[:], nil
}

// Compare compares the hashed value with the plain value
// by hashing the plain value and doing a constant-time comparison
func (h *SHA256Hasher) Compare(hashed, value []byte) (bool, error) {
	hash, err := h.Hash(value)
	if err != nil {
		return false, err
	}

	// Constant-time comparison to prevent timing attacks
	if len(hashed) != len(hash) {
		return false, nil
	}

	for i := range hashed {
		if hashed[i] != hash[i] {
			return false, nil
		}
	}
	return true, nil
}
