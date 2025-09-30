package configs

type SSAMConfig struct {
	AuthURL string `env:"AUTH_URL" envDefault:"http://localhost:7000"`
}
