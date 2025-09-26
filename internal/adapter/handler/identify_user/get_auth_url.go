package identifyuser

import (
	"net/http"

	"github.com/gin-gonic/gin"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type GetAuthURLRequest struct {
	Provider        string `json:"provider" binding:"required" example:"google"`
	ClientAppID     string `json:"client_app_id" binding:"required" example:"app_1234567890abcdef"`
	ClientAppSecret string `json:"client_app_secret" binding:"required" example:"secret_xyz789abc123def456"`
}

type GetAuthURLResponse struct {
	AuthURL string `json:"auth_url" example:"https://accounts.google.com/oauth/authorize?..."`
	State   string `json:"state" example:"random_state_string"`
}

func toGetAuthURLResponse(result *in.GetAuthURLResult) *GetAuthURLResponse {
	return &GetAuthURLResponse{
		AuthURL: result.AuthURL,
		State:   result.State,
	}
}

// GetAuthURL generates OAuth authorization URL
// @Summary Get OAuth authorization URL
// @Description Generate OAuth authorization URL for the specified provider
// @Tags auth
// @Accept json
// @Produce json
// @Param request body GetAuthURLRequest true "Auth URL request"
// @Success 200 {object} GetAuthURLResponse "Authorization URL and state"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /auth/auth-url [get]
func (h *Handler) GetAuthURL(c *gin.Context) {
	ctx := c.Request.Context()

	var req GetAuthURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	// Parse provider
	provider, err := sharedval.NewProvider(req.Provider)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	// Parse client app ID
	clientAppID := sharedval.NewSSAMClientID(req.ClientAppID)

	usecaseReq := &in.GetAuthURLRequest{
		Provider:        provider,
		ClientAppID:     clientAppID,
		ClientAppSecret: []byte(req.ClientAppSecret),
	}

	result, err := h.identifyUser.GetAuthURL(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toGetAuthURLResponse(result)
	c.JSON(http.StatusOK, response)
}
