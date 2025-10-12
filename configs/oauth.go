package configs

type OAuthConfig struct {
	TokenURL    string `env:"TOKEN_URL" validate:"required,url"`
	UserInfoURL string `env:"USER_INFO_URL" validate:"required,url"`
	AuthURL     string `env:"AUTH_URL" validate:"required,url"`
	JWKsURL     string `env:"JWKS_URL" validate:"required,url"`
	Issuer      string `env:"ISSUER" validate:"required,url"`
}

type OAuthConfigs struct {
	Google OAuthConfig `envPrefix:"GOOGLE_OAUTH_" validate:"required"`
	Kakao  OAuthConfig `envPrefix:"KAKAO_OAUTH_" validate:"required"`
	Naver  OAuthConfig `envPrefix:"NAVER_OAUTH_" validate:"required"`
}
