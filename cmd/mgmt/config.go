package main

import (
	"github.com/mandacode-com/mandacode-idp/internal/config"
)

// Config represents the application configuration
type Config struct {
	LogLevel  string
	HTTP      config.HTTP
	CORS      config.CORS
	DB        config.DB
	Encryptor config.Encryptor
	TxSession config.Session
	JWK       config.JWK
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	rawCfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	return &Config{
		LogLevel:  rawCfg.LogLevel,
		HTTP:      rawCfg.Mgmt.HTTP,
		CORS:      rawCfg.Mgmt.CORS,
		DB:        rawCfg.DB,
		Encryptor: rawCfg.Encryptor,
		TxSession: rawCfg.TxSession,
		JWK:       rawCfg.JWK,
	}, nil
}
