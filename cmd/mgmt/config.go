package main

import (
	"github.com/mandacode-lab/mc-idp/internal/config"
)

// Config represents the application configuration
type Config struct {
	LogLevel     string
	HTTP         config.HTTP
	CORS         config.CORS
	DB           config.DB
	Encryptor    config.Encryptor
	UserSession  config.UserSession
	AdminSession config.AdminSession
	JWKCache     config.JWKCache
	OAuth2Admin  config.OAuth2Admin
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	rawCfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	return &Config{
		LogLevel:     rawCfg.LogLevel,
		HTTP:         rawCfg.Mgmt.HTTP,
		CORS:         rawCfg.Mgmt.CORS,
		DB:           rawCfg.DB,
		Encryptor:    rawCfg.Encryptor,
		UserSession:  rawCfg.UserSession,
		AdminSession: rawCfg.Mgmt.AdminSession,
		JWKCache:     rawCfg.JWKCache,
		OAuth2Admin:  rawCfg.Mgmt.OAuth2Admin,
	}, nil
}
