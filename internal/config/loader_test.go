package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoad_ValidConfig(t *testing.T) {
	// Set config path environment variable
	configPath := filepath.Join("testdata", "valid_config.yaml")
	t.Setenv(ConfigPathEnv, configPath)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Check log level
	if cfg.LogLevel != "info" {
		t.Errorf("expected LogLevel 'info', got '%s'", cfg.LogLevel)
	}

	// Check auth HTTP config
	if cfg.Auth.HTTP.Host != "localhost" {
		t.Errorf("expected Auth.HTTP.Host 'localhost', got '%s'", cfg.Auth.HTTP.Host)
	}
	if cfg.Auth.HTTP.Port != "8080" {
		t.Errorf("expected Auth.HTTP.Port '8080', got '%s'", cfg.Auth.HTTP.Port)
	}
	if cfg.Auth.HTTP.ReadTimeout != 10*time.Second {
		t.Errorf("expected Auth.HTTP.ReadTimeout 10s, got %v", cfg.Auth.HTTP.ReadTimeout)
	}

	// Check auth CORS config
	if !cfg.Auth.CORS.Enabled {
		t.Error("expected Auth.CORS.Enabled to be true")
	}
	if len(cfg.Auth.CORS.AllowedOrigins) != 2 {
		t.Errorf("expected 2 allowed origins, got %d", len(cfg.Auth.CORS.AllowedOrigins))
	}

	// Check mgmt HTTP config
	if cfg.Mgmt.HTTP.Host != "localhost" {
		t.Errorf("expected Mgmt.HTTP.Host 'localhost', got '%s'", cfg.Mgmt.HTTP.Host)
	}
	if cfg.Mgmt.HTTP.Port != "8081" {
		t.Errorf("expected Mgmt.HTTP.Port '8081', got '%s'", cfg.Mgmt.HTTP.Port)
	}

	// Check DB config
	if cfg.DB.Host != "localhost" {
		t.Errorf("expected DB.Host 'localhost', got '%s'", cfg.DB.Host)
	}
	if cfg.DB.Port != "5432" {
		t.Errorf("expected DB.Port '5432', got '%s'", cfg.DB.Port)
	}
	if cfg.DB.SSLMode != "disable" {
		t.Errorf("expected DB.SSLMode 'disable', got '%s'", cfg.DB.SSLMode)
	}

	// Check encryptor config
	if cfg.Encryptor.Source != EncryptorSourceLocal {
		t.Errorf("expected Encryptor.Source 'local', got '%s'", cfg.Encryptor.Source)
	}
	if cfg.Encryptor.Local.Key != "test-encryption-key-32-bytes-long" {
		t.Errorf("unexpected local key: %s", cfg.Encryptor.Local.Key)
	}

	// Check JWK config
	if cfg.JWK.TTL != 24*time.Hour {
		t.Errorf("expected JWK.TTL 24h, got %v", cfg.JWK.TTL)
	}
	if cfg.JWK.Store.Redis.Host != "localhost" {
		t.Errorf("expected JWK.Store.Redis.Host 'localhost', got '%s'", cfg.JWK.Store.Redis.Host)
	}

	// Check refresh session config
	if cfg.RefreshSession.TTL != 7*24*time.Hour {
		t.Errorf("expected RefreshSession.TTL 7d, got %v", cfg.RefreshSession.TTL)
	}

	// Check tx session config
	if cfg.TxSession.TTL != time.Hour {
		t.Errorf("expected TxSession.TTL 1h, got %v", cfg.TxSession.TTL)
	}
}

func TestLoad_AWSEncryptorConfig(t *testing.T) {
	configPath := filepath.Join("testdata", "aws_encryptor_config.yaml")
	t.Setenv(ConfigPathEnv, configPath)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	// Check log level
	if cfg.LogLevel != "debug" {
		t.Errorf("expected LogLevel 'debug', got '%s'", cfg.LogLevel)
	}

	// Check encryptor config
	if cfg.Encryptor.Source != EncryptorSourceAWS {
		t.Errorf("expected Encryptor.Source 'aws', got '%s'", cfg.Encryptor.Source)
	}
	if cfg.Encryptor.AWS.Region != "us-east-1" {
		t.Errorf("expected AWS.Region 'us-east-1', got '%s'", cfg.Encryptor.AWS.Region)
	}
	if cfg.Encryptor.AWS.SecretName != "prod/encryption-key" {
		t.Errorf("expected AWS.SecretName 'prod/encryption-key', got '%s'", cfg.Encryptor.AWS.SecretName)
	}

	// Check JWK TTL
	if cfg.JWK.TTL != 168*time.Hour {
		t.Errorf("expected JWK.TTL 168h, got %v", cfg.JWK.TTL)
	}

	// Check DB SSL mode
	if cfg.DB.SSLMode != "require" {
		t.Errorf("expected DB.SSLMode 'require', got '%s'", cfg.DB.SSLMode)
	}
}

func TestLoad_InvalidConfig(t *testing.T) {
	configPath := filepath.Join("testdata", "invalid_config.yaml")
	t.Setenv(ConfigPathEnv, configPath)

	_, err := Load()
	if err == nil {
		t.Error("expected error for invalid config, got nil")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	configPath := filepath.Join("testdata", "nonexistent_config.yaml")
	t.Setenv(ConfigPathEnv, configPath)

	_, err := Load()
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}

func TestLoad_DefaultConfigPath(t *testing.T) {
	// Unset CONFIG_PATH env to use default path
	originalPath, exists := os.LookupEnv(ConfigPathEnv)
	if exists {
		os.Unsetenv(ConfigPathEnv)
		defer func() {
			if originalPath != "" {
				os.Setenv(ConfigPathEnv, originalPath)
			}
		}()
	}

	// Default path should be "./config.yaml"
	// Since we don't have that file, it should fail
	_, err := Load()
	if err == nil {
		t.Error("expected error when default config file doesn't exist")
	}
}

func TestLoad_MissingRequiredFields(t *testing.T) {
	// Create a temporary config with missing required fields
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "incomplete_config.yaml")

	content := []byte(`
log_level: info
auth:
  http:
    host: localhost
    # missing port - required field
  cors:
    enabled: true
    allowed_origins:
      - "*"
    allowed_methods:
      - GET
    allowed_headers:
      - "*"
    expose_headers: []
    allow_credentials: false
    max_age: 3600
mgmt:
  http:
    host: localhost
    port: 8081
  cors:
    enabled: true
    allowed_origins:
      - "*"
    allowed_methods:
      - GET
    allowed_headers:
      - "*"
    expose_headers: []
    allow_credentials: false
    max_age: 3600
db:
  host: localhost
  port: 5432
  # missing username - required field
  password: testpass
  database: testdb
  sslmode: disable
encryptor:
  source: local
  local:
    key: test-key-32-bytes-long-for-test
jwk:
  ttl: 24h
  store:
    redis:
      host: localhost
      port: 6379
      password: ""
      db: 0
refresh_session:
  ttl: 7d
  store:
    redis:
      host: localhost
      port: 6379
      password: ""
      db: 1
tx_session:
  ttl: 1h
  store:
    redis:
      host: localhost
      port: 6379
      password: ""
      db: 2
`)

	if err := os.WriteFile(configPath, content, 0644); err != nil {
		t.Fatalf("failed to create test config file: %v", err)
	}

	t.Setenv(ConfigPathEnv, configPath)

	_, err := Load()
	if err == nil {
		t.Error("expected validation error for missing required fields, got nil")
	}
}

func TestHTTP_Address(t *testing.T) {
	tests := []struct {
		name     string
		http     HTTP
		expected string
	}{
		{
			name: "localhost with port",
			http: HTTP{
				Host: "localhost",
				Port: "8080",
			},
			expected: "localhost:8080",
		},
		{
			name: "0.0.0.0 with port",
			http: HTTP{
				Host: "0.0.0.0",
				Port: "9090",
			},
			expected: "0.0.0.0:9090",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.http.Address(); got != tt.expected {
				t.Errorf("Address() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestDB_Address(t *testing.T) {
	db := DB{
		Host:     "localhost",
		Port:     "5432",
		Username: "testuser",
		Password: "testpass",
		Database: "testdb",
		SSLMode:  "disable",
	}

	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	if got := db.Address(); got != expected {
		t.Errorf("Address() = %v, want %v", got, expected)
	}
}

func TestRedis_Address(t *testing.T) {
	tests := []struct {
		name     string
		redis    Redis
		expected string
	}{
		{
			name: "localhost redis",
			redis: Redis{
				Host: "localhost",
				Port: "6379",
			},
			expected: "localhost:6379",
		},
		{
			name: "remote redis",
			redis: Redis{
				Host: "redis.example.com",
				Port: "6380",
			},
			expected: "redis.example.com:6380",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.redis.Address(); got != tt.expected {
				t.Errorf("Address() = %v, want %v", got, tt.expected)
			}
		})
	}
}
