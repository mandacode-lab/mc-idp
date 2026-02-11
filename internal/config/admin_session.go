package config

import "time"

type AdminSession struct {
	TTL   time.Duration `mapstructure:"ttl"`
	Store struct {
		Redis Redis `mapstructure:"redis"`
	} `mapstructure:"store"`
	Cookie Cookie `mapstructure:"cookie"`
}
