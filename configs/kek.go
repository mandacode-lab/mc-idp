package configs

type KekConfig struct {
	KEK string `env:"KEK_KEY" envDefault:""`
}
