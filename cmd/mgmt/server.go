package main

import (
	"context"

	"github.com/rs/zerolog/log"
	"go.uber.org/fx"

	"github.com/mandacode-lab/mc-idp/ent"
	"github.com/mandacode-lab/mc-idp/internal/adapter/http/router"
	"github.com/mandacode-lab/mc-idp/internal/infra/http"
	portlogger "github.com/mandacode-lab/mc-idp/internal/port/logger"
	"github.com/redis/go-redis/v9"
)

// NewServer creates and configures the HTTP server
func NewServer(cfg *Config, mgmtRouter *router.MgmtRouterConfig, log portlogger.Logger) (*http.Server, error) {
	server := http.NewServer(&cfg.HTTP, &cfg.CORS, log)

	// Setup routes
	router.SetupMgmtRouter(server.GetEngine(), mgmtRouter)

	return server, nil
}

// StartServer starts the HTTP server
func StartServer(lc fx.Lifecycle, server *http.Server, cfg *Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info().Str("addr", cfg.HTTP.Address()).Msg("Starting mgmt server")

			// Start server in background
			go func() {
				if err := server.Run(ctx); err != nil {
					log.Error().Err(err).Msg("Server failed")
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info().Msg("Stopping mgmt server")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
			defer cancel()
			return server.Stop(shutdownCtx)
		},
	})
}

// RegisterHooks registers lifecycle hooks for database and Redis
func RegisterHooks(lc fx.Lifecycle, entClient *ent.Client, redisClient *redis.Client) {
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
