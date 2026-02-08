package config

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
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

	// Enable automatic environment variable reading
	v.AutomaticEnv()

	// Get config path from environment variable or use default
	configPath := os.Getenv(ConfigPathEnv)
	if configPath == "" {
		configPath = DefaultConfigPath
	}

	// Read YAML file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML into raw map
	var rawConfig map[string]any
	if err := yaml.Unmarshal(data, &rawConfig); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Convert camelCase keys to snake_case
	convertedConfig := convertKeysToSnakeCase(rawConfig)

	// Marshal back to YAML
	convertedData, err := yaml.Marshal(convertedConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal converted config: %w", err)
	}

	// Load converted config into viper
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(convertedData)); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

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
	// JWK Cache Store Redis
	_ = v.BindEnv("jwk_cache.store.redis.password", "JWK_CACHE_STORE_REDIS_PASSWORD")
	_ = v.BindEnv("jwk_cache.store.redis.sentinelPassword", "JWK_CACHE_STORE_REDIS_SENTINEL_PASSWORD")
	// Auth Session Store Redis
	_ = v.BindEnv("auth_session.store.redis.password", "AUTH_SESSION_STORE_REDIS_PASSWORD")
	_ = v.BindEnv("auth_session.store.redis.sentinelPassword", "AUTH_SESSION_STORE_REDIS_SENTINEL_PASSWORD")
	// User Session Store Redis
	_ = v.BindEnv("user_session.store.redis.password", "USER_SESSION_STORE_REDIS_PASSWORD")
	_ = v.BindEnv("user_session.store.redis.sentinelPassword", "USER_SESSION_STORE_REDIS_SENTINEL_PASSWORD")
}

// Regex patterns for camelCase to snake_case conversion
// Source: https://stackoverflow.com/a/56616250 (CC BY-SA 4.0)
var matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")
var matchAllCap = regexp.MustCompile("([a-z0-9])([A-Z])")

// toSnakeCase converts a camelCase string to snake_case
func toSnakeCase(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

// convertKeysToSnakeCase recursively converts all map keys from camelCase to snake_case
func convertKeysToSnakeCase(m map[string]any) map[string]any {
	result := make(map[string]any)
	for key, value := range m {
		snakeKey := toSnakeCase(key)
		switch v := value.(type) {
		case map[string]any:
			result[snakeKey] = convertKeysToSnakeCase(v)
		case []any:
			result[snakeKey] = convertSliceKeys(v)
		default:
			result[snakeKey] = value
		}
	}
	return result
}

// convertSliceKeys converts keys in slice elements if they are maps
func convertSliceKeys(s []any) []any {
	result := make([]any, len(s))
	for i, item := range s {
		if m, ok := item.(map[string]any); ok {
			result[i] = convertKeysToSnakeCase(m)
		} else {
			result[i] = item
		}
	}
	return result
}
