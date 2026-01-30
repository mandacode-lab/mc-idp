package config

import "time"

// HTTP represents HTTP server configuration
type HTTP struct {
	Port            string        `mapstructure:"port" validate:"required,numeric"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	Host            string        `mapstructure:"host" validate:"required"`
}

// Address returns the server address
func (c HTTP) Address() string {
	return c.Host + ":" + c.Port
}
