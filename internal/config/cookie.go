package config

import "time"

type Cookie struct {
	CookieName string        `mapstructure:"cookie_name" validate:"required"`
	Domain     string        `mapstructure:"domain"`
	Path       string        `mapstructure:"path" validate:"required"`
	MaxAge     time.Duration `mapstructure:"max_age" validate:"required,gt=0"`
	Secure     bool          `mapstructure:"secure"`
	HttpOnly   bool          `mapstructure:"http_only"`
	SameSite   string        `mapstructure:"same_site" validate:"required,oneof=lax strict none"`
}
