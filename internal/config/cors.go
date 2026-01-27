package config

// CORS represents CORS configuration
type CORS struct {
	Enabled          bool     `env:"ENABLED" envDefault:"false"`
	AllowedOrigins   []string `env:"ALLOWED_ORIGINS" envSeparator:"," envDefault:"*"`
	AllowedMethods   []string `env:"ALLOWED_METHODS" envSeparator:"," envDefault:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
	AllowedHeaders   []string `env:"ALLOWED_HEADERS" envSeparator:"," envDefault:"Origin,Content-Length,Content-Type,Authorization,Accept,X-Requested-With"`
	ExposeHeaders    []string `env:"EXPOSE_HEADERS" envSeparator:","`
	AllowCredentials bool     `env:"ALLOW_CREDENTIALS" envDefault:"false"`
	MaxAge           int      `env:"MAX_AGE" envDefault:"43200"` // 12 hours in seconds
}
