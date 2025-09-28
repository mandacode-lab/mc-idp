package configs

type ManagementConfig struct {
	Env      string         `env:"ENV" envDefault:"prod"`
	Server   ServerConfig   `envPrefix:""`
	Postgres PostgresConfig `envPrefix:""`
	Redis    RedisConfig    `envPrefix:""`
	Kek      KekConfig      `envPrefix:""`
}
