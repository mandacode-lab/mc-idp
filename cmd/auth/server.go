package main

import (
	"context"

	"github.com/rs/zerolog/log"
	"go.uber.org/fx"

	"github.com/mandacode-com/mandacode-idp/ent"
	"github.com/mandacode-com/mandacode-idp/internal/adapter/http/router"
	"github.com/mandacode-com/mandacode-idp/internal/infra/http"
	redisinfra "github.com/mandacode-com/mandacode-idp/internal/infra/redis"
)

// NewServer creates and configures the HTTP server
func NewServer(cfg *Config, authRouter *router.AuthRouterConfig) (*http.Server, error) {
	server := http.NewServer(&cfg.HTTP, &cfg.CORS, &log.Logger)

	// Setup routes
	router.SetupAuthRouter(server.GetEngine(), authRouter)

	return server, nil
}

// StartServer starts the HTTP server
func StartServer(lc fx.Lifecycle, server *http.Server, cfg *Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info().Str("addr", cfg.HTTP.Address()).Msg("Starting auth server")

			// Start server in background
			go func() {
				if err := server.Run(ctx); err != nil {
					log.Error().Err(err).Msg("Server failed")
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info().Msg("Stopping auth server")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
			defer cancel()
			return server.Stop(shutdownCtx)
		},
	})
}

// RegisterHooks registers lifecycle hooks for database and Redis
func RegisterHooks(lc fx.Lifecycle, entClient *ent.Client, redisClient *redisinfra.Client) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info().Msg("Starting dependencies")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info().Msg("Closing dependencies")

			// Close database connection
			if err := entClient.Close(); err != nil {
				log.Error().Err(err).Msg("Failed to close database")
			}

			// Close Redis connection
			if err := redisClient.Close(); err != nil {
				log.Error().Err(err).Msg("Failed to close Redis")
			}

			return nil
		},
	})
}
