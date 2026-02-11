package config

import "time"

type AdminSession struct {
	TTL   time.Duration `mapstructure:"ttl" validate:"required,min=1"`
	Store struct {
		Redis Redis `mapstructure:"redis" validate:"required"`
	} `mapstructure:"store" validate:"required"`
	Cookie Cookie `mapstructure:"cookie" validate:"required"`
}
