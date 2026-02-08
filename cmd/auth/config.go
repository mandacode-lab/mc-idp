package main

import (
	"github.com/mandacode-lab/mc-idp/internal/config"
)

// Config represents the application configuration
type Config struct {
	LogLevel    string
	HTTP        config.HTTP
	CORS        config.CORS
	DB          config.DB
	Encryptor   config.Encryptor
	AuthSession config.AuthSession
	UserSession config.UserSession
	JWKCache    config.JWKCache
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	rawCfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	return &Config{
		LogLevel:    rawCfg.LogLevel,
		HTTP:        rawCfg.Auth.HTTP,
		CORS:        rawCfg.Auth.CORS,
		DB:          rawCfg.DB,
		Encryptor:   rawCfg.Encryptor,
		AuthSession: rawCfg.AuthSession,
		UserSession: rawCfg.UserSession,
		JWKCache:    rawCfg.JWKCache,
	}, nil
}
