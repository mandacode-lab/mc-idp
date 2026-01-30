package config

import "fmt"

// Redis represents Redis configuration
type Redis struct {
	Host     string `mapstructure:"host" validate:"required"`
	Port     string `mapstructure:"port" validate:"required,numeric"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db" validate:"min=0,max=15"`
}

// Address returns the Redis connection address
func (c Redis) Address() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}
