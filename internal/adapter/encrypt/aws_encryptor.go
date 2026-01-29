package encrypt

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/mandacode-com/mandacode-idp/internal/config"
	"github.com/mandacode-com/mandacode-idp/internal/domain"
	encryptport "github.com/mandacode-com/mandacode-idp/internal/port/encrypt"
)

// awsEncryptor implements encrypt.Encryptor using AES-256-GCM with a key fetched from AWS Secrets Manager.
type awsEncryptor struct {
	key []byte
}

// NewAwsEncryptor creates a new AES-256-GCM encryptor by fetching the key from AWS Secrets Manager.
func NewAwsEncryptor(ctx context.Context, cfg config.Encryptor) (encryptport.Encryptor, error) {
	if cfg.AWS.SecretName == "" {
		return nil, errors.New("AWS secret name cannot be empty")
	}

	// Load AWS configuration with default credential chain
	awsCfg, err := awsconfig.LoadDefaultConfig(context.TODO(),
		awsconfig.WithRegion(cfg.AWS.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS configuration: %w", err)
	}

	// Create Secrets Manager client
	client := secretsmanager.NewFromConfig(awsCfg)

	// Fetch the secret value
	key, err := fetchSecretValue(ctx, client, cfg.AWS.SecretName)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch secret from AWS: %w", err)
	}

	return &awsEncryptor{key: key}, nil
}

// fetchSecretValue retrieves the secret value from AWS Secrets Manager.
func fetchSecretValue(ctx context.Context, client *secretsmanager.Client, secretName string) ([]byte, error) {
	input := &secretsmanager.GetSecretValueInput{
		SecretId: &secretName,
	}

	result, err := client.GetSecretValue(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to get secret value: %w", err)
	}

	// Parse the secret as JSON
	var secretData map[string]string
	if result.SecretString != nil {
		if err := json.Unmarshal([]byte(*result.SecretString), &secretData); err != nil {
			return nil, fmt.Errorf("failed to parse secret JSON: %w", err)
		}
	} else if result.SecretBinary != nil {
		if err := json.Unmarshal(result.SecretBinary, &secretData); err != nil {
			return nil, fmt.Errorf("failed to parse secret binary JSON: %w", err)
		}
	} else {
		return nil, errors.New("secret value is empty")
	}

	// Extract the key field (default: "key")
	keyHex, ok := secretData["key"]
	if !ok {
		return nil, errors.New("key field 'key' not found in secret")
	}

	if keyHex == "" {
		return nil, errors.New("key field 'key' is empty")
	}

	// Decode hex string
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to decode key from hex: %w", err)
	}

	if len(key) != 32 {
		return nil, errors.New("invalid key length: must be 32 bytes (64 hex chars) for AES-256")
	}

	return key, nil
}

// Encrypt encrypts the given plaintext using AES-256-GCM.
// Returns base64-encoded ciphertext (nonce + ciphertext + tag).
func (e *awsEncryptor) Encrypt(plainText *domain.SecureBytes) ([]byte, error) {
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
func (e *awsEncryptor) Decrypt(cipherText []byte) (*domain.SecureBytes, error) {
	if len(cipherText) == 0 {
		return nil, errors.New("invalid ciphertext format")
	}

	// Decode from base64
	ciphertext := make([]byte, base64.StdEncoding.DecodedLen(len(cipherText)))
	n, err := base64.StdEncoding.Decode(ciphertext, cipherText)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errors.New("invalid ciphertext format"), err)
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
		return nil, fmt.Errorf("%w: %v", errors.New("decryption failed"), err)
	}

	return domain.NewSecureBytes(plaintext), nil
}
