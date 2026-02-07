package config

// Redis represents Redis configuration
type Redis struct {
	Mode     RedisMode `mapstructure:"mode" validate:"required,oneof=standalone sentinel cluster"`
	Addrs    []string  `mapstructure:"addrs" validate:"required,min=1"`
	Password string    `mapstructure:"password"`
	DB       int       `mapstructure:"db" validate:"min=0,max=15"`
	Prefix   string    `mapstructure:"prefix" validate:"required"`

	// Sentinel-specific configuration
	MasterName string `mapstructure:"master_name,omitempty"`
}

// RedisMode represents Redis connection mode
type RedisMode string

const (
	RedisModeStandalone RedisMode = "standalone"
	RedisModeSentinel   RedisMode = "sentinel"
	RedisModeCluster    RedisMode = "cluster"
)
