package kek

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/mandacode-com/mandacode-idp/internal/port/out"
)

const (
	NonceSize = 12 // 96-bit nonce for AES-GCM
)

type AESKekProvider struct {
	kek map[string][]byte // Key versions -> KEK mapping
}

func NewAESKekProvider(kek []byte) (out.KekProvider, error) {
	if len(kek) != 32 {
		return nil, fmt.Errorf("KEK must be 32 bytes (256 bits), got %d bytes", len(kek))
	}

	return &AESKekProvider{
		kek: map[string][]byte{
			"default": kek,
		},
	}, nil
}

func NewAESKekProviderFromHex(kekHex string) (out.KekProvider, error) {
	kek, err := hex.DecodeString(kekHex)
	if err != nil {
		return nil, fmt.Errorf("decoding KEK hex: %w", err)
	}

	if len(kek) != 32 {
		return nil, fmt.Errorf("KEK must be 32 bytes (256 bits), got %d bytes", len(kek))
	}

	return &AESKekProvider{
		kek: map[string][]byte{
			"default": kek,
		},
	}, nil
}

func (p *AESKekProvider) Encrypt(ctx context.Context, plaintext []byte, keyVersion string) (ciphertext, nonce string, err error) {
	kek, exists := p.kek[keyVersion]
	if !exists {
		return "", "", fmt.Errorf("key version %s not found", keyVersion)
	}

	block, err := aes.NewCipher(kek)
	if err != nil {
		return "", "", fmt.Errorf("creating cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", fmt.Errorf("creating GCM: %w", err)
	}

	nonceBytes, err := func() ([]byte, error) {
		bytes := make([]byte, NonceSize)
		_, err := rand.Read(bytes)
		return bytes, err
	}()
	if err != nil {
		return "", "", fmt.Errorf("generating nonce: %w", err)
	}

	ciphertextBytes := aesGCM.Seal(nil, nonceBytes, plaintext, nil)
	return hex.EncodeToString(ciphertextBytes), hex.EncodeToString(nonceBytes), nil
}

func (p *AESKekProvider) Decrypt(ctx context.Context, ciphertext, nonce, keyVersion string) (plaintext []byte, err error) {
	kek, exists := p.kek[keyVersion]
	if !exists {
		return nil, fmt.Errorf("key version %s not found", keyVersion)
	}

	ciphertextBytes, err := hex.DecodeString(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("decoding ciphertext hex: %w", err)
	}

	nonceBytes, err := hex.DecodeString(nonce)
	if err != nil {
		return nil, fmt.Errorf("decoding nonce hex: %w", err)
	}

	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	plaintext, err = aesGCM.Open(nil, nonceBytes, ciphertextBytes, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	return plaintext, nil
}
