package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

const (
	// ContextKeySubject is the context key for user ID (subject)
	ContextKeySubject = "subject"
)

// UserIDMiddleware adds the user ID from x-user-id header to the context
func UserIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userIDStr := c.GetHeader("x-user-id")
		if userIDStr != "" {
			subject, err := user.NewSubject(userIDStr)
			if err == nil {
				c.Set(ContextKeySubject, subject)
			}
			// If invalid, just skip - don't return error
		}
		c.Next()
	}
}

// GetSubjectFromContext retrieves the user ID (subject) from the gin context
func GetSubjectFromContext(c *gin.Context) (user.Subject, error) {
	val, exists := c.Get(ContextKeySubject)
	if !exists {
		return "", errors.New("subject not found in context")
	}

	valStr, ok := val.(string)
	if !ok {
		return "", errors.New("subject in context has invalid type")
	}
	subject, err := user.NewSubject(valStr)
	if err != nil {
		return "", err
	}
	return subject, nil
}
