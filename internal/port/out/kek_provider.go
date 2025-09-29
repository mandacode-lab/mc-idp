package out

import "context"

// KekProvider provides Key Encryption Key services for simple encryption
type KekProvider interface {
	// Encrypt encrypts data using the Key Encryption Key
	Encrypt(ctx context.Context, plaintext []byte, keyVersion string) (ciphertext, nonce string, err error)

	// Decrypt decrypts data using the Key Encryption Key
	Decrypt(ctx context.Context, ciphertext, nonce, keyVersion string) (plaintext []byte, err error)
}
