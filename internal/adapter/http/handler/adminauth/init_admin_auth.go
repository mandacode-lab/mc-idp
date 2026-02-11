package adminauth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	appadminauth "github.com/mandacode-lab/mc-idp/internal/application/adminauth"
)

type InitAdminAuthResponse struct {
	AuthorizationURL string `json:"authorization_url"`
}

type InitAdminAuthHandler struct {
	service appadminauth.InitAdminAuthService
}

func NewInitAdminAuthHandler(svc appadminauth.InitAdminAuthService) *InitAdminAuthHandler {
	return &InitAdminAuthHandler{
		service: svc,
	}
}

// Handle returns the OAuth2 authorization URL for admin login
// @Summary Get admin authorization URL
// @Description Returns the OAuth2 authorization URL for admin authentication
// @Tags admin
// @Accept json
// @Produce json
// @Success 200 {object} InitAdminAuthResponse "Authorization URL returned successfully"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/admin/oauth2/authorize [post]
func (h *InitAdminAuthHandler) Handle(c *gin.Context) {
	result, err := h.service.Execute(c.Request.Context())
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, InitAdminAuthResponse{
		AuthorizationURL: result.AuthorizationURL,
	})
}
