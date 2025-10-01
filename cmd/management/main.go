package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-contrib/cors"
	"github.com/joho/godotenv"
	"github.com/mandacode-com/mandacode-idp/cmd/shared"
	"github.com/mandacode-com/mandacode-idp/configs"
	_ "github.com/mandacode-com/mandacode-idp/docs/management"
	"github.com/mandacode-com/merver"
	"github.com/rs/zerolog/log"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Mandacode IDP Management API
// @version 1.0
// @description Identity Provider Management API for Mandacode platform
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
		if err := godotenv.Load(".env.dev.management"); err != nil {
			log.Debug().Msg("No .env.dev.management file found, using system environment")
		}
	}

	// Load configuration
	var config configs.ManagementConfig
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

	// Setup CORS configuration for management API
	corsConfig := cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization", "Accept", "X-Requested-With"},
		AllowCredentials: true,
		MaxAge:           12 * 3600, // 12 hours
	}

	// Setup HTTP server with CORS middleware
	server := shared.SetupServer(&config.Server, &logger, cors.New(corsConfig))
	engine := server.GetEngine()

	// Register routes
	userMgmtHandler := adapter.ProvideUserMgmtHandler()
	usersGroup := engine.Group("/users")
	userMgmtHandler.RegisterRoutes(usersGroup)

	oauthClientMgmtHandler := adapter.ProvideOAuthClientMgmtHandler()
	clientsGroup := engine.Group("/oauth-clients")
	oauthClientMgmtHandler.RegisterRoutes(clientsGroup)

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
