package configs

import (
	"github.com/caarlos0/env/v10"
)

func LoadConfig[T any](config *T) error {
	if err := env.Parse(config); err != nil {
		return err
	}
	return nil
}
