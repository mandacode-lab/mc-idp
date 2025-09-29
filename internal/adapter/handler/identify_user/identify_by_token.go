package identifyuser

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

// IdentifyByToken identifies user by OAuth access token
// @Summary Identify user by OAuth token
// @Description Identify user using OAuth access token from provider
// @Tags auth
// @Produce json
// @Param Authorization header string true "Bearer token" example:"Bearer access_token_from_provider"
// @Param provider query string true "Provider" example:"google"
// @Param client_id query string true "Client App ID" example:"app_1234567890abcdef"
// @Param client_secret query string true "Client App Secret" example:"secret_xyz789abc123def456"
// @Success 200 {object} UserIdentityResponse "User identity information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 401 {object} merrmid.ErrorResponse "Authentication failed"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /auth/token [get]
func (h *Handler) IdentifyByToken(c *gin.Context) {
	ctx := c.Request.Context()

	// Get token from Authorization header
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		err := merr.New(merr.ErrBadRequest, "Authorization header is required", nil)
		_ = c.Error(err)
		return
	}

	// Extract Bearer token
	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == authHeader {
		err := merr.New(merr.ErrBadRequest, "Authorization header must use Bearer scheme", nil)
		_ = c.Error(err)
		return
	}

	// Get query parameters
	providerStr := c.Query("provider")
	clientIDStr := c.Query("client_id")
	clientSecretStr := c.Query("client_secret")

	if providerStr == "" {
		err := merr.New(merr.ErrBadRequest, "provider query parameter is required", nil)
		_ = c.Error(err)
		return
	}

	if clientIDStr == "" {
		err := merr.New(merr.ErrBadRequest, "client_id query parameter is required", nil)
		_ = c.Error(err)
		return
	}

	if clientSecretStr == "" {
		err := merr.New(merr.ErrBadRequest, "client_secret query parameter is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse provider
	provider, err := vo.NewProvider(providerStr)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	// Parse client app ID
	clientAppID := clientIDStr

	usecaseReq := &in.IdentifyByTokenRequest{
		Provider:        provider,
		Token:           token,
		ClientAppID:     clientAppID,
		ClientAppSecret: []byte(clientSecretStr),
	}

	result, err := h.identifyUser.IdentifyByToken(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toUserIdentityResponse(result)
	c.JSON(http.StatusOK, response)
}
