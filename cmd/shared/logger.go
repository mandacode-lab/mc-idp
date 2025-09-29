package shared

import (
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"
)

func SetupLogger(env string) zerolog.Logger {
	logLevel := zerolog.InfoLevel
	var output io.Writer = os.Stdout

	switch strings.ToLower(env) {
	case "dev", "development":
		logLevel = zerolog.DebugLevel
		output = zerolog.ConsoleWriter{Out: os.Stdout}
	case "prod", "production":
		logLevel = zerolog.InfoLevel
		output = os.Stdout
	}

	zerolog.SetGlobalLevel(logLevel)
	return zerolog.New(output).With().Timestamp().Logger()
}