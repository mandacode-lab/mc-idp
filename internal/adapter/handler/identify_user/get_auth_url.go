package identifyuser

import (
	"net/http"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

type GetAuthURLResponse struct {
	AuthURL string `json:"auth_url" example:"https://accounts.google.com/oauth/authorize?..."`
}

func toGetAuthURLResponse(result *in.GetAuthURLResult) *GetAuthURLResponse {
	return &GetAuthURLResponse{
		AuthURL: result.AuthURL,
	}
}

// GetAuthURL generates OAuth authorization URL
// @Summary Get OAuth authorization URL
// @Description Generate OAuth authorization URL for the specified provider
// @Tags auth
// @Produce json
// @Param provider query string true "OAuth provider" example:"google"
// @Param client_id query string true "Client app ID" example:"app_1234567890abcdef"
// @Param client_secret query string true "Client app secret" example:"secret_xyz789abc123def456"
// @Success 200 {object} GetAuthURLResponse "Authorization URL"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /auth/auth-url [get]
func (h *Handler) GetAuthURL(c *gin.Context) {
	ctx := c.Request.Context()

	// Get query parameters
	providerStr := c.Query("provider")
	clientIDStr := c.Query("client_id")
	clientSecretStr := c.Query("client_secret")

	if providerStr == "" || clientIDStr == "" || clientSecretStr == "" {
		err := merr.New(merr.ErrBadRequest, "missing required query parameters", nil)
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

	usecaseReq := &in.GetAuthURLRequest{
		Provider:        provider,
		ClientAppID:     clientAppID,
		ClientAppSecret: []byte(clientSecretStr),
	}

	result, err := h.identifyUser.GetAuthURL(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toGetAuthURLResponse(result)
	c.JSON(http.StatusOK, response)
}
