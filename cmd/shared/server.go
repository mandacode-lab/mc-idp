package shared

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/configs"
	merrmid "github.com/mandacode-com/merr/middleware"
	mervermid "github.com/mandacode-com/merver/middleware"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func SetupGinEngine(env string, logger zerolog.Logger, middlewares ...gin.HandlerFunc) *gin.Engine {
	if env == "prod" || env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	// Add custom middlewares first (like CORS)
	for _, middleware := range middlewares {
		engine.Use(middleware)
	}

	// Add default middleware
	engine.Use(mervermid.GinZeroLogger(&logger))
	engine.Use(merrmid.GinErrorHandler())
	engine.Use(gin.Recovery())

	// Disable trailing slash redirect to avoid 301 redirects
	engine.RedirectTrailingSlash = false

	// Health check endpoint
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	return engine
}

func StartServer(ctx context.Context, engine *gin.Engine, config configs.ServerConfig) *http.Server {
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", config.Host, config.Port),
		Handler:      engine,
		ReadTimeout:  config.ReadTimeout,
		WriteTimeout: config.WriteTimeout,
		IdleTimeout:  config.IdleTimeout,
	}

	go func() {
		log.Info().Msgf("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed to start")
		}
	}()

	return server
}

func GracefulShutdown(ctx context.Context, server *http.Server, shutdownTimeout time.Duration) {
	<-ctx.Done()
	log.Info().Msg("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server shutdown complete")
}

