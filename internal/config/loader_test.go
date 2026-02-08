package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Get absolute path to test config file
	testConfigPath := filepath.Join("testdata", "test_config.yaml")
	absPath, err := filepath.Abs(testConfigPath)
	require.NoError(t, err)

	// Set config path environment variable
	_ = os.Setenv(ConfigPathEnv, absPath)
	defer func() { _ = os.Unsetenv(ConfigPathEnv) }()

	// Load config
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify basic fields
	assert.Equal(t, "info", cfg.LogLevel)

	// Verify DB config
	assert.Equal(t, "localhost", cfg.DB.Host)
	assert.Equal(t, "5432", cfg.DB.Port)
	assert.Equal(t, "testuser", cfg.DB.Username)
	assert.Equal(t, "testpass", cfg.DB.Password)
	assert.Equal(t, "testdb", cfg.DB.Database)
	assert.Equal(t, "disable", cfg.DB.SSLMode)

	// Verify JWK config
	assert.Equal(t, 24*time.Hour, cfg.JWKCache.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.JWKCache.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.JWKCache.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.JWKCache.Store.Redis.Password)
	assert.Equal(t, 0, cfg.JWKCache.Store.Redis.DB)
	assert.Equal(t, "jwks", cfg.JWKCache.Store.Redis.Prefix)

	// Verify AuthSession config
	assert.Equal(t, 168*time.Hour, cfg.AuthSession.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.AuthSession.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.AuthSession.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.AuthSession.Store.Redis.Password)
	assert.Equal(t, 1, cfg.AuthSession.Store.Redis.DB)
	assert.Equal(t, "refresh", cfg.AuthSession.Store.Redis.Prefix)

	// Verify UserSession config
	assert.Equal(t, 1*time.Hour, cfg.UserSession.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.UserSession.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.UserSession.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.UserSession.Store.Redis.Password)
	assert.Equal(t, 2, cfg.UserSession.Store.Redis.DB)
	assert.Equal(t, "tx", cfg.UserSession.Store.Redis.Prefix)

	// Verify Encryptor config
	assert.Equal(t, EncryptorSourceLocal, cfg.Encryptor.Source)
	assert.NotNil(t, cfg.Encryptor.Local)
	assert.Nil(t, cfg.Encryptor.AWS, "AWS should be nil when source is local")
	assert.Equal(t, "test-encryption-key-32-bytes-long", cfg.Encryptor.Local.Key)

	// Verify Auth HTTP config
	assert.Equal(t, "localhost", cfg.Auth.HTTP.Host)
	assert.Equal(t, "8080", cfg.Auth.HTTP.Port)
	assert.Equal(t, 10*time.Second, cfg.Auth.HTTP.ReadTimeout)
	assert.Equal(t, 10*time.Second, cfg.Auth.HTTP.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.Auth.HTTP.IdleTimeout)
	assert.Equal(t, 10*time.Second, cfg.Auth.HTTP.ShutdownTimeout)

	// Verify Mgmt HTTP config
	assert.Equal(t, "localhost", cfg.Mgmt.HTTP.Host)
	assert.Equal(t, "8081", cfg.Mgmt.HTTP.Port)
	assert.Equal(t, 10*time.Second, cfg.Mgmt.HTTP.ReadTimeout)
	assert.Equal(t, 10*time.Second, cfg.Mgmt.HTTP.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.Mgmt.HTTP.IdleTimeout)
	assert.Equal(t, 10*time.Second, cfg.Mgmt.HTTP.ShutdownTimeout)
}

func TestLoadWithEnvOverride(t *testing.T) {
	// Get absolute path to test config file
	testConfigPath := filepath.Join("testdata", "test_config.yaml")
	absPath, err := filepath.Abs(testConfigPath)
	require.NoError(t, err)

	// Set config path environment variable
	_ = os.Setenv(ConfigPathEnv, absPath)
	defer func() { _ = os.Unsetenv(ConfigPathEnv) }()

	// Set override environment variables
	_ = os.Setenv("DB_PASSWORD", "env_password")
	_ = os.Setenv("JWK_CACHE_STORE_REDIS_PASSWORD", "env_jwk_password")
	_ = os.Setenv("AUTH_SESSION_STORE_REDIS_PASSWORD", "env_refresh_password")
	_ = os.Setenv("USER_SESSION_STORE_REDIS_PASSWORD", "env_tx_password")
	_ = os.Setenv("ENCRYPTOR_LOCAL_KEY", "env-encryption-key-32-bytes-long-key")

	defer func() {
		_ = os.Unsetenv("DB_PASSWORD")
		_ = os.Unsetenv("JWK_CACHE_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("AUTH_SESSION_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("USER_SESSION_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("ENCRYPTOR_LOCAL_KEY")
	}()

	// Load config
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify environment variables override config file values
	assert.Equal(t, "env_password", cfg.DB.Password, "DB_PASSWORD should override config file")
	assert.Equal(t, "env_jwk_password", cfg.JWKCache.Store.Redis.Password, "JWK_CACHE_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env_refresh_password", cfg.AuthSession.Store.Redis.Password, "AUTH_SESSION_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env_tx_password", cfg.UserSession.Store.Redis.Password, "USER_SESSION_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env-encryption-key-32-bytes-long-key", cfg.Encryptor.Local.Key, "ENCRYPTOR_LOCAL_KEY should override config file")
}
