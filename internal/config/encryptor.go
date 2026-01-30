package config

// EncryptorSource represents the source of encryption key
type EncryptorSource string

const (
	// EncryptorSourceLocal uses a local key from environment variable
	EncryptorSourceLocal EncryptorSource = "local"
	// EncryptorSourceAWS uses AWS Secrets Manager to fetch the key
	EncryptorSourceAWS EncryptorSource = "aws"
)

// Encryptor represents encryption configuration
type Encryptor struct {
	// Source determines where to fetch the encryption key from (local or aws)
	// Default: local
	Source EncryptorSource `mapstructure:"source" validate:"required,oneof=local aws"`
	Local  LocalEncryptor  `mapstructure:"local" validate:"required_if=Source local"`
	AWS    AWSEncryptor    `mapstructure:"aws" validate:"required_if=Source aws"`
}

type LocalEncryptor struct {
	Key string `mapstructure:"key"`
}

type AWSEncryptor struct {
	Region     string `mapstructure:"region"`
	SecretName string `mapstructure:"secret_name"`
}
