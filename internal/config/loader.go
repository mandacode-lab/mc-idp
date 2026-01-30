package config

import (
	"fmt"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
)

var validate = validator.New()

const (
	// DefaultConfigPath is the default path to the configuration file
	DefaultConfigPath = "./config.yaml"
	// ConfigPathEnv is the environment variable name for the config path
	ConfigPathEnv = "CONFIG_PATH"
)

// Load loads the full unified configuration
func Load() (*Config, error) {
	v := viper.New()

	// Enable automatic env reading
	v.AutomaticEnv()

	// Get config path from environment variable or use default
	configPath := os.Getenv(ConfigPathEnv)
	if configPath == "" {
		configPath = DefaultConfigPath
	}

	// Read config file
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Bind environment variables for sensitive fields
	// Environment variables take precedence over YAML values
	bindEnvVars(v)

	// Unmarshal into config struct
	cfg := &Config{}
	if err := v.Unmarshal(cfg, viper.DecodeHook(
		mapstructure.ComposeDecodeHookFunc(
			mapstructure.StringToTimeDurationHookFunc(),
			mapstructure.StringToSliceHookFunc(","),
		),
	)); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	switch cfg.Encryptor.Source {
	case EncryptorSourceLocal:
		cfg.Encryptor.AWS = nil
	case EncryptorSourceAWS:
		cfg.Encryptor.Local = nil
	default:
		return nil, fmt.Errorf("unsupported encryptor source: %s", cfg.Encryptor.Source)
	}

	// Validate configuration
	if err := validate.Struct(cfg); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

// bindEnvVars binds environment variables to config fields
// Env vars take precedence over YAML values
func bindEnvVars(v *viper.Viper) {
	// Database
	_ = v.BindEnv("db.password", "DB_PASSWORD")

	// Encryptor - Local
	_ = v.BindEnv("encryptor.local.key", "ENCRYPTOR_LOCAL_KEY")

	// Encryptor - AWS
	_ = v.BindEnv("encryptor.aws.region", "ENCRYPTOR_AWS_REGION")
	_ = v.BindEnv("encryptor.aws.secret_name", "ENCRYPTOR_AWS_SECRET_NAME")

	// JWK Store Redis
	_ = v.BindEnv("jwk.store.redis.password", "JWK_STORE_REDIS_PASSWORD")

	// Refresh Session Store Redis
	_ = v.BindEnv("refresh_session.store.redis.password", "REFRESH_SESSION_STORE_REDIS_PASSWORD")

	// TX Session Store Redis
	_ = v.BindEnv("tx_session.store.redis.password", "TX_SESSION_STORE_REDIS_PASSWORD")
}
