package main

import (
	"github.com/caarlos0/env/v11"
	"github.com/mandacode-com/mandacode-idp/internal/config"
)

// Config represents the application configuration
type Config struct {
	LogLevel  string           `env:"LOG_LEVEL" envDefault:"info"`
	HTTP      config.HTTP      `envPrefix:"HTTP_"`
	CORS      config.CORS      `envPrefix:"CORS_"`
	DB        config.DB        `envPrefix:"DB_"`
	Redis     config.Redis     `envPrefix:"REDIS_"`
	Encryptor config.Encryptor `envPrefix:"ENCRYPTOR_"`
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
