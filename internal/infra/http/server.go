package http

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/mandacode-lab/mc-idp/internal/adapter/http/middleware"
	"github.com/mandacode-lab/mc-idp/internal/config"
	"github.com/mandacode-lab/mc-idp/internal/port/logger"

	merrmid "github.com/go-mandacode/merr/middleware"
)

// Server wraps gin engine with HTTP server functionality
type Server struct {
	http   *http.Server
	engine *gin.Engine
	logger logger.Logger
}

// ServerOption is a function that configures the Server
type ServerOption func(*Server)

// WithMiddleware adds additional middleware to the server
func WithMiddleware(middlewares ...gin.HandlerFunc) ServerOption {
	return func(s *Server) {
		s.engine.Use(middlewares...)
	}
}

// Run starts the HTTP server
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info().Str("addr", s.http.Addr).Msg("starting HTTP server")
	if err := s.http.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		s.logger.Error().Err(err).Msg("failed to start HTTP server")
		return err
	}
	return nil
}

// Stop stops the HTTP server gracefully
func (s *Server) Stop(ctx context.Context) error {
	s.logger.Info().Msg("stopping HTTP server")
	if err := s.http.Shutdown(ctx); err != nil {
		s.logger.Error().Err(err).Msg("failed to gracefully shutdown HTTP server")
		return err
	}
	s.logger.Info().Msg("HTTP server stopped gracefully")
	return nil
}

// GetEngine returns the underlying gin.Engine for route registration
func (s *Server) GetEngine() *gin.Engine {
	return s.engine
}

// NewServer creates a new HTTP server with the given configuration and options
func NewServer(httpCfg *config.HTTP, corsCfg *config.CORS, log logger.Logger, opts ...ServerOption) *Server {
	engine := gin.New()

	// Disable automatic redirects
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false

	// Setup CORS if enabled
	if corsCfg.Enabled {
		corsConfig := cors.Config{
			AllowOrigins:     corsCfg.AllowedOrigins,
			AllowMethods:     corsCfg.AllowedMethods,
			AllowHeaders:     corsCfg.AllowedHeaders,
			ExposeHeaders:    corsCfg.ExposeHeaders,
			AllowCredentials: corsCfg.AllowCredentials,
			MaxAge:           time.Duration(corsCfg.MaxAge) * time.Second,
		}
		engine.Use(cors.New(corsConfig))
		log.Info().
			Strs("allowed_origins", corsCfg.AllowedOrigins).
			Bool("allow_credentials", corsCfg.AllowCredentials).
			Msg("CORS middleware enabled")
	}

	// Default middleware stack
	engine.Use(middleware.LoggingMiddleware(log))
	engine.Use(merrmid.GinErrorHandler())
	engine.Use(gin.Recovery())

	// Health check endpoints
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	engine.GET("/ready", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ready"})
	})

	engine.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(204)
	})

	// Apply additional options
	server := &Server{
		engine: engine,
		logger: log,
		http: &http.Server{
			Addr:         httpCfg.Address(),
			Handler:      engine,
			ReadTimeout:  httpCfg.ReadTimeout,
			WriteTimeout: httpCfg.WriteTimeout,
			IdleTimeout:  httpCfg.IdleTimeout,
		},
	}

	for _, opt := range opts {
		opt(server)
	}

	return server
}
