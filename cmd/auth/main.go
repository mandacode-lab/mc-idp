package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
	"github.com/mandacode-com/mandacode-idp/cmd/shared"
	"github.com/mandacode-com/mandacode-idp/configs"
	_ "github.com/mandacode-com/mandacode-idp/docs/auth"
	"github.com/mandacode-com/merver"
	"github.com/rs/zerolog/log"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Mandacode IDP Auth API
// @version 1.0
// @description Identity Provider Authentication API for Mandacode platform
//
// @contact.name API Support
//
// @schemes http https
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
	server := shared.SetupServer(&config.Server, &logger)
	engine := server.GetEngine()

	// Register routes
	identifyUserHandler := adapter.ProvideIdentifyUserHandler()
	authGroup := engine.Group("/auth")
	identifyUserHandler.RegisterRoutes(authGroup)

	// Swagger documentation
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Setup graceful shutdown
	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-signalChan
		log.WithLevel(shared.SystemLevel).Msgf("received shutdown signal: %s", sig.String())
		cancel()
	}()

	srvGroup := merver.NewServerGroup(server)
	if err := srvGroup.Run(ctx); err != nil {
		logger.Fatal().Str("error", err.Error()).Msg("failed to run server group")
	}
}
