package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/mandacode-lab/mc-idp/internal/config"
)

const (
	// ContextKeySessionID is the key for storing session ID in gin context
	ContextKeySessionID = "session_id"
	// ContextKeyNewSessionID is the key for storing new session ID to be saved in cookie
	ContextKeyNewSessionID = "new_session_id"
)

// AdminSessionMiddleware manages admin session cookies
type AdminSessionMiddleware struct {
	cfg config.Cookie
}

// NewAdminSessionMiddleware creates a new admin session middleware
func NewAdminSessionMiddleware(cfg config.Cookie) *AdminSessionMiddleware {
	return &AdminSessionMiddleware{
		cfg: cfg,
	}
}

// Middleware returns the gin middleware function
func (m *AdminSessionMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read session from cookie and store in context
		sessionID, err := c.Cookie(m.cfg.CookieName)
		if err == nil && sessionID != "" {
			c.Set(ContextKeySessionID, sessionID)
		}

		c.Next()
	}
}
