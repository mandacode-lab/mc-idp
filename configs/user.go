package configs

type UserConfig struct {
	Env      string         `env:"ENV" envDefault:"prod"`
	Server   ServerConfig   `envPrefix:""`
	Postgres PostgresConfig `envPrefix:""`
	SSAM     SSAMConfig     `envPrefix:"SSAM_"`
}
