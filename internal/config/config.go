package config

type Config struct {
	LogLevel string `mapstructure:"log_level" validate:"required,oneof=debug info warn error"`
	Auth     struct {
		HTTP HTTP `mapstructure:"http" validate:"required"`
		CORS CORS `mapstructure:"cors" validate:"required"`
	} `mapstructure:"auth" validate:"required"`
	Mgmt struct {
		HTTP HTTP `mapstructure:"http" validate:"required"`
		CORS CORS `mapstructure:"cors" validate:"required"`
	} `mapstructure:"mgmt" validate:"required"`
	DB             DB        `mapstructure:"db" validate:"required"`
	Encryptor      Encryptor `mapstructure:"encryptor" validate:"required"`
	JWK            JWK       `mapstructure:"jwk" validate:"required"`
	RefreshSession Session   `mapstructure:"refresh_session" validate:"required"`
	TxSession      Session   `mapstructure:"tx_session" validate:"required"`
}
