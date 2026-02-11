package config

type OAuth2Admin struct {
	AuthorizationURL string   `mapstructure:"authorization_url" validate:"required,url"`
	TokenURL         string   `mapstructure:"token_url" validate:"required,url"`
	UserInfoURL      string   `mapstructure:"user_info_url" validate:"required,url"`
	RedirectURI      string   `mapstructure:"redirect_uri" validate:"required,url"`
	ClientID         string   `mapstructure:"client_id" validate:"required"`
	ClientSecret     string   `mapstructure:"client_secret" validate:"required"`
	Scopes           []string `mapstructure:"scopes" validate:"required,min=1"`
}
