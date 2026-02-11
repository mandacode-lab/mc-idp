package config

type OAuth2Admin struct {
	AuthorizationURL string   `mapstructure:"authorization_url"`
	TokenURL         string   `mapstructure:"token_url"`
	UserInfoURL      string   `mapstructure:"user_info_url"`
	RedirectURI      string   `mapstructure:"redirect_uri"`
	ClientID         string   `mapstructure:"client_id"`
	ClientSecret     string   `mapstructure:"client_secret"`
	Scopes           []string `mapstructure:"scopes"`
}
