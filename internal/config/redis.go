package config

import "fmt"

// Redis represents Redis configuration
type Redis struct {
	Host     string `env:"HOST" envDefault:"localhost"`
	Port     string `env:"PORT" envDefault:"6379"`
	Password string `env:"PASSWORD" envDefault:""`
	DB       int    `env:"DB" envDefault:"0"`
}

// Address returns the Redis connection address
func (c Redis) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}
