package config

// Encryption represents encryption configuration
type Encryptor struct {
	// Key is the encryption key (32 bytes for AES-256)
	// Must be hex-encoded
	Key string `env:"KEY" envDefault:""`
}
