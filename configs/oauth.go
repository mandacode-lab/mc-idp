package configs

type OAuthConfig struct {
	TokenURL    string `env:"TOKEN_URL"`
	UserInfoURL string `env:"USER_INFO_URL"`
	AuthURL     string `env:"AUTH_URL"`
	JWKsURL     string `env:"JWKS_URL"`
	Issuer      string `env:"ISSUER"`
}

type OAuthConfigs struct {
	Google OAuthConfig `envPrefix:"GOOGLE_OAUTH_"`
	Kakao  OAuthConfig `envPrefix:"KAKAO_OAUTH_"`
	Naver  OAuthConfig `envPrefix:"NAVER_OAUTH_"`
}
