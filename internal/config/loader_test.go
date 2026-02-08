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
	assert.Equal(t, 24*time.Hour, cfg.JWK.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.JWK.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.JWK.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.JWK.Store.Redis.Password)
	assert.Equal(t, 0, cfg.JWK.Store.Redis.DB)
	assert.Equal(t, "jwks", cfg.JWK.Store.Redis.Prefix)

	// Verify RefreshSession config
	assert.Equal(t, 168*time.Hour, cfg.RefreshSession.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.RefreshSession.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.RefreshSession.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.RefreshSession.Store.Redis.Password)
	assert.Equal(t, 1, cfg.RefreshSession.Store.Redis.DB)
	assert.Equal(t, "refresh", cfg.RefreshSession.Store.Redis.Prefix)

	// Verify TxSession config
	assert.Equal(t, 1*time.Hour, cfg.TxSession.TTL)
	assert.Equal(t, RedisModeStandalone, cfg.TxSession.Store.Redis.Mode)
	assert.Equal(t, []string{"localhost:6379"}, cfg.TxSession.Store.Redis.Addrs)
	assert.Equal(t, "", cfg.TxSession.Store.Redis.Password)
	assert.Equal(t, 2, cfg.TxSession.Store.Redis.DB)
	assert.Equal(t, "tx", cfg.TxSession.Store.Redis.Prefix)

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
	_ = os.Setenv("JWK_STORE_REDIS_PASSWORD", "env_jwk_password")
	_ = os.Setenv("REFRESH_SESSION_STORE_REDIS_PASSWORD", "env_refresh_password")
	_ = os.Setenv("TX_SESSION_STORE_REDIS_PASSWORD", "env_tx_password")
	_ = os.Setenv("ENCRYPTOR_LOCAL_KEY", "env-encryption-key-32-bytes-long-key")

	defer func() {
		_ = os.Unsetenv("DB_PASSWORD")
		_ = os.Unsetenv("JWK_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("REFRESH_SESSION_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("TX_SESSION_STORE_REDIS_PASSWORD")
		_ = os.Unsetenv("ENCRYPTOR_LOCAL_KEY")
	}()

	// Load config
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// Verify environment variables override config file values
	assert.Equal(t, "env_password", cfg.DB.Password, "DB_PASSWORD should override config file")
	assert.Equal(t, "env_jwk_password", cfg.JWK.Store.Redis.Password, "JWK_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env_refresh_password", cfg.RefreshSession.Store.Redis.Password, "REFRESH_SESSION_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env_tx_password", cfg.TxSession.Store.Redis.Password, "TX_SESSION_STORE_REDIS_PASSWORD should override config file")
	assert.Equal(t, "env-encryption-key-32-bytes-long-key", cfg.Encryptor.Local.Key, "ENCRYPTOR_LOCAL_KEY should override config file")
}
