package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/mandacode-lab/mc-idp/test"
	"github.com/mandacode-lab/mc-idp/test/e2e/container"
)

// SetTestEnv sets environment variables for testing
func SetTestEnv(lc *container.Lifecycle) {
	postgres := lc.Postgres()
	_ = lc.Redis()

	// Database
	_ = os.Setenv("DB_PASSWORD", postgres.Password)

	// Encryptor (use local for testing)
	_ = os.Setenv("ENCRYPTOR_LOCAL_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")

	// JWK Cache Store Redis
	_ = os.Setenv("JWK_CACHE_STORE_REDIS_PASSWORD", "")
	_ = os.Setenv("JWK_CACHE_STORE_REDIS_SENTINEL_PASSWORD", "")

	// Auth Session Store Redis
	_ = os.Setenv("AUTH_SESSION_STORE_REDIS_PASSWORD", "")
	_ = os.Setenv("AUTH_SESSION_STORE_REDIS_SENTINEL_PASSWORD", "")

	// User Session Store Redis
	_ = os.Setenv("USER_SESSION_STORE_REDIS_PASSWORD", "")
	_ = os.Setenv("USER_SESSION_STORE_REDIS_SENTINEL_PASSWORD", "")

	// Admin Session Store Redis
	_ = os.Setenv("MGMT_ADMIN_SESSION_STORE_REDIS_PASSWORD", "")
	_ = os.Setenv("MGMT_ADMIN_SESSION_STORE_REDIS_SENTINEL_PASSWORD", "")
}

// GetConfigPath loads test config, overrides with container values, and returns the temp file path
func GetConfigPath(lc *container.Lifecycle) (string, error) {
	postgres := lc.Postgres()
	redis := lc.Redis()

	// Load base config
	config, err := loadTestConfig()
	if err != nil {
		return "", err
	}

	// Override with container values
	overrideWithContainerValues(config, postgres, redis)

	// Write to temp file
	return writeConfigToTempFile(config)
}

// loadTestConfig loads the base test config YAML
func loadTestConfig() (map[string]any, error) {
	testConfigPath := getTestConfigPath()
	content, err := os.ReadFile(testConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read test config: %w", err)
	}

	var config map[string]any
	if err := yaml.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("failed to parse yaml: %w", err)
	}

	return config, nil
}

// overrideWithContainerValues overrides config with container connection values
func overrideWithContainerValues(config map[string]any, postgres *container.PostgresContainer, redis *container.RedisContainer) {
	// Override database values
	setNestedValue(config, []string{"db", "host"}, postgres.Host)
	setNestedValue(config, []string{"db", "port"}, postgres.Port)
	setNestedValue(config, []string{"db", "username"}, postgres.Username)
	setNestedValue(config, []string{"db", "password"}, postgres.Password)
	setNestedValue(config, []string{"db", "database"}, postgres.Database)

	// Override redis values - construct address string
	redisAddr := fmt.Sprintf("%s:%s", redis.Host, redis.Port)

	// Update all Redis configurations with the container address
	// Since addrs is an array, we need to set the entire array
	setNestedValue(config, []string{"jwk_cache", "store", "redis", "addrs"}, []any{redisAddr})
	setNestedValue(config, []string{"auth_session", "store", "redis", "addrs"}, []any{redisAddr})
	setNestedValue(config, []string{"user_session", "store", "redis", "addrs"}, []any{redisAddr})
	setNestedValue(config, []string{"mgmt", "admin_session", "store", "redis", "addrs"}, []any{redisAddr})
}

// writeConfigToTempFile marshals config to YAML and writes to a temp file
func writeConfigToTempFile(config map[string]any) (string, error) {
	yamlContent, err := yaml.Marshal(config)
	if err != nil {
		return "", fmt.Errorf("failed to marshal yaml: %w", err)
	}

	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		return "", err
	}

	if _, err := tmpFile.Write(yamlContent); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpFile.Name())
		return "", err
	}
	_ = tmpFile.Close()

	return tmpFile.Name(), nil
}

// setNestedValue sets a value in a nested map using a path
func setNestedValue(m map[string]any, path []string, value any) {
	if len(path) == 0 {
		return
	}

	if len(path) == 1 {
		m[path[0]] = value
		return
	}

	key := path[0]
	next, ok := m[key]
	if !ok {
		next = make(map[string]any)
		m[key] = next
	}

	nextMap, ok := next.(map[string]any)
	if !ok {
		nextMap = make(map[string]any)
		m[key] = nextMap
	}

	setNestedValue(nextMap, path[1:], value)
}

// getTestConfigPath returns the path to the test config file
func getTestConfigPath() string {
	return test.GetProjectRoot() + "/test/e2e/config/test_config.yaml"
}
