package adminauth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appadminauth "github.com/mandacode-lab/mc-idp/internal/application/adminauth"
	"github.com/mandacode-lab/mc-idp/internal/config"
)

type CompleteAdminAuthRequest struct {
	Code string `json:"code" binding:"required"`
}

type CompleteAdminAuthResponse struct {
	SessionID string `json:"session_id"`
}

type CompleteAdminAuthHandler struct {
	service appadminauth.CompleteAdminAuthService
	cfg     config.Cookie
}

func NewCompleteAdminAuthHandler(
	svc appadminauth.CompleteAdminAuthService,
	cfg config.Cookie,
) *CompleteAdminAuthHandler {
	return &CompleteAdminAuthHandler{
		service: svc,
		cfg:     cfg,
	}
}

// Handle completes OAuth2 admin authentication and issues admin session
// @Summary Complete admin authentication
// @Description Exchanges OAuth2 code for tokens, retrieves user info, and issues admin session
// @Tags mgmt
// @Accept json
// @Produce json
// @Param request body CompleteAdminAuthRequest true "Complete admin auth request"
// @Success 200 {object} CompleteAdminAuthResponse "Admin authenticated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/admin/oauth2/callback [post]
func (h *CompleteAdminAuthHandler) Handle(c *gin.Context) {
	var req CompleteAdminAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := appadminauth.CompleteAdminAuthCmd{
		Code: req.Code,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	// Set new session ID in context for middleware to set cookie
	sameSite := parseSameSite(h.cfg.SameSite)
	c.SetSameSite(sameSite)
	c.SetCookie(
		h.cfg.CookieName,
		result.SessionID,
		int(h.cfg.MaxAge.Seconds()),
		h.cfg.Path,
		h.cfg.Domain,
		h.cfg.Secure,
		h.cfg.HttpOnly,
	)

	c.JSON(http.StatusOK, CompleteAdminAuthResponse{
		SessionID: result.SessionID,
	})
}

func parseSameSite(s string) http.SameSite {
	switch strings.ToLower(s) {
	case "strict":
		return http.SameSiteStrictMode
	case "none":
		return http.SameSiteNoneMode
	case "lax", "":
		return http.SameSiteLaxMode
	default:
		return http.SameSiteLaxMode
	}
}
