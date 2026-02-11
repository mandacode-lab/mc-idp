package config

type Config struct {
	LogLevel string `mapstructure:"log_level" validate:"required,oneof=debug info warn error"`
	Auth     struct {
		HTTP HTTP `mapstructure:"http" validate:"required"`
		CORS CORS `mapstructure:"cors" validate:"required"`
	} `mapstructure:"auth" validate:"required"`
	Mgmt struct {
		HTTP         HTTP         `mapstructure:"http" validate:"required"`
		CORS         CORS         `mapstructure:"cors" validate:"required"`
		AdminSession AdminSession `mapstructure:"admin_session" validate:"required"`
		OAuth2Admin  OAuth2Admin  `mapstructure:"oauth2_admin" validate:"required"`
	} `mapstructure:"mgmt" validate:"required"`
	DB          DB          `mapstructure:"db" validate:"required"`
	Encryptor   Encryptor   `mapstructure:"encryptor" validate:"required"`
	AuthSession AuthSession `mapstructure:"auth_session" validate:"required"`
	UserSession UserSession `mapstructure:"user_session" validate:"required"`
	JWKCache    JWKCache    `mapstructure:"jwk_cache" validate:"required"`
}
