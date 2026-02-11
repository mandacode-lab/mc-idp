package adminauth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appadminauth "github.com/mandacode-lab/mc-idp/internal/application/adminauth"
)

type CompleteAdminAuthRequest struct {
	Code string `json:"code" binding:"required"`
}

type CompleteAdminAuthResponse struct {
	SessionID string `json:"session_id"`
}

type CompleteAdminAuthHandler struct {
	service appadminauth.CompleteAdminAuthService
}

func NewCompleteAdminAuthHandler(svc appadminauth.CompleteAdminAuthService) *CompleteAdminAuthHandler {
	return &CompleteAdminAuthHandler{
		service: svc,
	}
}

// Handle completes OAuth2 admin authentication and issues admin session
// @Summary Complete admin authentication
// @Description Exchanges OAuth2 code for tokens, retrieves user info, and issues admin session
// @Tags admin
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

	c.JSON(http.StatusOK, CompleteAdminAuthResponse{
		SessionID: result.SessionID,
	})
}
