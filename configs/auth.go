package configs

type AuthConfig struct {
	Env      string         `env:"ENV" envDefault:"prod"`
	Server   ServerConfig   `envPrefix:""`
	Postgres PostgresConfig `envPrefix:""`
	Redis    RedisConfig    `envPrefix:""`
	Kek      KekConfig      `envPrefix:""`
	OAuth    OAuthConfigs   `envPrefix:""`
	SSAM     SSAMConfig     `envPrefix:"SSAM_"`
}
