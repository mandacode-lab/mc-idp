package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-lab/mc-idp/internal/config"
	portadminsession "github.com/mandacode-lab/mc-idp/internal/port/admin/session"
)

const (
	// ContextKeySessionID is the key for storing session ID in gin context
	ContextKeySessionID = "session_id"
	// ContextKeyAdminSession is the key for storing admin session in gin context
	ContextKeyAdminSession = "admin_session"
)

// AdminSessionMiddleware manages admin session cookies
type AdminSessionMiddleware struct {
	cfg   config.Cookie
	store portadminsession.AdminSessionStore
}

// NewAdminSessionMiddleware creates a new admin session middleware
func NewAdminSessionMiddleware(cfg config.Cookie, store portadminsession.AdminSessionStore) *AdminSessionMiddleware {
	return &AdminSessionMiddleware{
		cfg:   cfg,
		store: store,
	}
}

// Middleware returns the gin middleware function
func (m *AdminSessionMiddleware) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Read session from cookie
		sessionID, err := c.Cookie(m.cfg.CookieName)
		if err != nil || sessionID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Validate session from store
		session, err := m.store.Get(c.Request.Context(), sessionID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			c.Abort()
			return
		}

		// Store session ID and session data in context
		c.Set(ContextKeySessionID, sessionID)
		c.Set(ContextKeyAdminSession, session)

		c.Next()
	}
}
