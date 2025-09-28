package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/mandacode-com/mandacode-idp/cmd/shared"
	"github.com/mandacode-com/mandacode-idp/configs"
	"github.com/rs/zerolog/log"
)

func main() {
	// Setup context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Load environment variables
	if os.Getenv("ENV") != "prod" {
		if err := godotenv.Load(".env.dev.auth"); err != nil {
			log.Debug().Msg("No .env.dev.auth file found, using system environment")
		}
	}

	// Load configuration
	var config configs.AuthConfig
	if err := configs.LoadConfig(&config); err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Setup logger
	logger := shared.SetupLogger(config.Env)

	// Initialize dependencies
	adapter, err := NewAdapter(config, logger)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize adapter")
	}
	defer func() {
		if err := adapter.Close(); err != nil {
			logger.Fatal().Err(err).Msg("Failed to close adapter")
		}
	}()

	// Setup HTTP server
	engine := shared.SetupGinEngine(config.Env, logger)

	// Register routes
	identifyUserHandler := adapter.ProvideIdentifyUserHandler()
	authGroup := engine.Group("/auth")
	identifyUserHandler.RegisterRoutes(authGroup)

	// Start server
	server := shared.StartServer(ctx, engine, config.Server)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	cancel()
	shared.GracefulShutdown(ctx, server, config.Server.ShutdownTimeout)
}
