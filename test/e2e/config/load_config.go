package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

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

	// JWK Store Redis
	_ = os.Setenv("JWK_STORE_REDIS_PASSWORD", "")

	// Refresh Session Store Redis
	_ = os.Setenv("REFRESH_SESSION_STORE_REDIS_PASSWORD", "")

	// TX Session Store Redis
	_ = os.Setenv("TX_SESSION_STORE_REDIS_PASSWORD", "")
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
func loadTestConfig() (map[string]interface{}, error) {
	testConfigPath := getTestConfigPath()
	content, err := os.ReadFile(testConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read test config: %w", err)
	}

	var config map[string]interface{}
	if err := yaml.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("failed to parse yaml: %w", err)
	}

	return config, nil
}

// overrideWithContainerValues overrides config with container connection values
func overrideWithContainerValues(config map[string]interface{}, postgres *container.PostgresContainer, redis *container.RedisContainer) {
	// Override database values
	setNestedValue(config, []string{"db", "host"}, postgres.Host)
	setNestedValue(config, []string{"db", "port"}, postgres.Port)
	setNestedValue(config, []string{"db", "username"}, postgres.Username)
	setNestedValue(config, []string{"db", "password"}, postgres.Password)
	setNestedValue(config, []string{"db", "database"}, postgres.Database)

	// Override redis values
	redisPaths := [][]string{
		{"jwk", "store", "redis", "host"},
		{"jwk", "store", "redis", "port"},
		{"refresh_session", "store", "redis", "host"},
		{"refresh_session", "store", "redis", "port"},
		{"tx_session", "store", "redis", "host"},
		{"tx_session", "store", "redis", "port"},
	}
	for _, path := range redisPaths {
		if path[len(path)-1] == "host" {
			setNestedValue(config, path, redis.Host)
		} else if path[len(path)-1] == "port" {
			setNestedValue(config, path, redis.Port)
		}
	}
}

// writeConfigToTempFile marshals config to YAML and writes to a temp file
func writeConfigToTempFile(config map[string]interface{}) (string, error) {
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
func setNestedValue(m map[string]interface{}, path []string, value interface{}) {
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
		next = make(map[string]interface{})
		m[key] = next
	}

	nextMap, ok := next.(map[string]interface{})
	if !ok {
		nextMap = make(map[string]interface{})
		m[key] = nextMap
	}

	setNestedValue(nextMap, path[1:], value)
}

// getTestConfigPath returns the path to the test config file
func getTestConfigPath() string {
	return getProjectRoot() + "/test/e2e/config/test_config.yaml"
}

// getProjectRoot finds the project root directory
func getProjectRoot() string {
	dir, _ := os.Getwd()
	for {
		if _, err := os.Stat(dir + "/go.mod"); err == nil {
			return dir
		}
		parent := dir[:max(len(dir)-1, 0)]
		idx := len(parent) - 1
		for idx >= 0 && parent[idx] != '/' {
			idx--
		}
		if idx < 0 {
			break
		}
		dir = parent[:idx]
		if dir == parent {
			break
		}
	}
	return "."
}
