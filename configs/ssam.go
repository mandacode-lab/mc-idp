package configs

type SSAMConfig struct {
	URL string `env:"URL" envDefault:"http://localhost:7000"`
}
