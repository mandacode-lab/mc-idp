package config

import "time"

// HTTP represents HTTP server configuration
type HTTP struct {
	Port            string        `env:"PORT" envDefault:"8080"`
	ReadTimeout     time.Duration `env:"READ_TIMEOUT" envDefault:"10s"`
	WriteTimeout    time.Duration `env:"WRITE_TIMEOUT" envDefault:"10s"`
	IdleTimeout     time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"5s"`
	Host            string        `env:"HOST" envDefault:"0.0.0.0"`
}

// Address returns the server address
func (c HTTP) Address() string {
	return c.Host + ":" + c.Port
}
