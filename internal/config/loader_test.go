package config

import (
	"path/filepath"
	"testing"
	"time"
)

var testConfigPath = filepath.Join("testdata", "test.config.yaml")

// loadTestConfig loads the test config
func loadTestConfig(t *testing.T) *Config {
	t.Helper()
	t.Setenv(ConfigPathEnv, testConfigPath)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	return cfg
}

// Load Tests

func TestLoad_ValidConfig(t *testing.T) {
	cfg := loadTestConfig(t)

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

	// Check encryptor config
	if cfg.Encryptor.Source != EncryptorSourceLocal {
		t.Errorf("expected Encryptor.Source 'local', got '%s'", cfg.Encryptor.Source)
	}

	// Check JWK config
	if cfg.JWK.TTL != 24*time.Hour {
		t.Errorf("expected JWK.TTL 24h, got %v", cfg.JWK.TTL)
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	t.Setenv(ConfigPathEnv, "/nonexistent/config.yaml")

	_, err := Load()
	if err == nil {
		t.Error("expected error for nonexistent file, got nil")
	}
}
