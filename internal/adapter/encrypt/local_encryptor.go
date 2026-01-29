package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/mandacode-com/mandacode-idp/internal/config"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	"github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
)

// localEncryptor implements encrypt.Encryptor using AES-256-GCM with a local key.
type localEncryptor struct {
	key []byte
}

// NewLocalEncryptor creates a new AES-256-GCM encryptor from encryption config.
func NewLocalEncryptor(cfg config.Encryptor) (encrypt.Encryptor, error) {
	key, err := hex.DecodeString(cfg.Local.Key)
	if err != nil {
		return nil, fmt.Errorf("failed to decode key: %w", err)
	}

	if len(key) != 32 {
		return nil, errors.New("invalid key length: must be 32 bytes (64 hex chars) for AES-256")
	}

	return &localEncryptor{key: key}, nil
}

// Encrypt encrypts the given plaintext using AES-256-GCM.
// Returns base64-encoded ciphertext (nonce + ciphertext + tag).
func (e *localEncryptor) Encrypt(plainText *domain.SecureBytes) ([]byte, error) {
	if plainText == nil {
		return nil, errors.New("plaintext cannot be nil")
	}

	data, err := plainText.Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get plaintext bytes: %w", err)
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Seal appends the nonce and ciphertext together
	ciphertext := gcm.Seal(nonce, nonce, data, nil)

	// Encode to base64 for storage
	encoded := make([]byte, base64.StdEncoding.EncodedLen(len(ciphertext)))
	base64.StdEncoding.Encode(encoded, ciphertext)

	return encoded, nil
}

// Decrypt decrypts the given ciphertext using AES-256-GCM.
// Expects base64-encoded ciphertext (nonce + ciphertext + tag).
func (e *localEncryptor) Decrypt(cipherText []byte) (*domain.SecureBytes, error) {
	if len(cipherText) == 0 {
		return nil, errors.New("invalid ciphertext format")
	}

	// Decode from base64
	ciphertext := make([]byte, base64.StdEncoding.DecodedLen(len(cipherText)))
	n, err := base64.StdEncoding.Decode(ciphertext, cipherText)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ciphertext: %w", err)
	}
	ciphertext = ciphertext[:n]

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("invalid ciphertext format")
	}

	nonce := ciphertext[:nonceSize]
	ciphertext = ciphertext[nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt ciphertext: %w", err)
	}

	return domain.NewSecureBytes(plaintext), nil
}
