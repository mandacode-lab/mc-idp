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
	Source EncryptorSource    `env:"ENCRYPTOR_SOURCE" envDefault:"local"`
	Local  LocalEncryptorKey  `envPrefix:"LOCAL_"`
	AWS    AWSEncryptorConfig `envPrefix:"AWS_"`
}

type LocalEncryptorKey struct {
	Key string `env:"KEY" envDefault:""`
}

type AWSEncryptorConfig struct {
	Region     string `env:"REGION"`
	SecretName string `env:"SECRET_NAME"`
}
