package configs

import (
	"github.com/caarlos0/env/v10"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func LoadConfig[T any](config *T) error {
	if err := env.Parse(config); err != nil {
		return err
	}

	// Validate config
	if err := validate.Struct(config); err != nil {
		return err
	}

	return nil
}
