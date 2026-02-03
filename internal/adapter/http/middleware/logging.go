package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-lab/mc-idp/internal/port/logger"
)

// LoggingMiddleware creates a gin middleware that logs HTTP requests using the logger port
func LoggingMiddleware(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		// Create log event with context
		event := log.WithContext(c.Request.Context())

		// Check for errors added via c.Error()
		errors := c.Errors
		hasErrors := len(errors) > 0

		// Build log chain - status check takes priority over errors
		switch {
		case status >= 500:
			logEvent := event.Error().
				Str("method", method).
				Str("path", path).
				Str("query", query).
				Int("status", status).
				Int64("latency_ms", latency.Milliseconds()).
				Str("client_ip", clientIP)
			// Log errors if present
			if hasErrors {
				errorMsgs := make([]string, 0, len(errors))
				for _, e := range errors {
					errorMsgs = append(errorMsgs, e.Error())
				}
				logEvent.Strs("errors", errorMsgs)
				if errors[0] != nil {
					logEvent.Err(errors[0].Err)
				}
			}
			logEvent.Msg("HTTP request")

		case status >= 400:
			logEvent := event.Warn().
				Str("method", method).
				Str("path", path).
				Str("query", query).
				Int("status", status).
				Int64("latency_ms", latency.Milliseconds()).
				Str("client_ip", clientIP)
			// Log errors if present
			if hasErrors {
				errorMsgs := make([]string, 0, len(errors))
				for _, e := range errors {
					errorMsgs = append(errorMsgs, e.Error())
				}
				logEvent.Strs("errors", errorMsgs)
				if errors[0] != nil {
					logEvent.Err(errors[0].Err)
				}
			}
			logEvent.Msg("HTTP request")

		case hasErrors:
			// Errors exist but status is 2xx-3xx (abnormal situation)
			logEvent := event.Error().
				Str("method", method).
				Str("path", path).
				Str("query", query).
				Int("status", status).
				Int64("latency_ms", latency.Milliseconds()).
				Str("client_ip", clientIP).
				Int("error_count", len(errors))
			if errors[0] != nil {
				logEvent.Err(errors[0].Err)
			}
			errorMsgs := make([]string, 0, len(errors))
			for _, e := range errors {
				errorMsgs = append(errorMsgs, e.Error())
			}
			logEvent.Strs("errors", errorMsgs).Msg("HTTP request")

		default:
			event.Info().
				Str("method", method).
				Str("path", path).
				Str("query", query).
				Int("status", status).
				Int64("latency_ms", latency.Milliseconds()).
				Str("client_ip", clientIP).
				Msg("HTTP request")
		}
	}
}
