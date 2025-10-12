package identifyuser

import (
	"net/http"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

type IdentifyByIDTokenRequest struct {
	Provider        string `json:"provider" binding:"required" example:"google"`
	IDToken         string `json:"id_token" binding:"required" example:"eyJhbGciOiJSUzI1NiIsImtpZCI6..."`
	ClientAppID     string `json:"client_app_id" binding:"required" example:"app_1234567890abcdef"`
	ClientAppSecret string `json:"client_app_secret" binding:"required" example:"secret_xyz789abc123def456"`
}

// IdentifyByIDToken identifies user by OpenID Connect ID token
// @Summary Identify user by OpenID Connect ID token
// @Description Identify user using OpenID Connect ID token (JWT) from provider
// @Tags auth
// @Accept json
// @Produce json
// @Param request body IdentifyByIDTokenRequest true "Identity by ID token request"
// @Success 200 {object} UserIdentityResponse "User identity information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 401 {object} merrmid.ErrorResponse "Authentication failed"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /auth/id-token [post]
func (h *Handler) IdentifyByIDToken(c *gin.Context) {
	ctx := c.Request.Context()

	var req IdentifyByIDTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	// Parse provider
	provider, err := vo.NewProvider(req.Provider)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid provider", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.IdentifyByIDTokenRequest{
		Provider:        provider,
		IDToken:         req.IDToken,
		ClientAppID:     req.ClientAppID,
		ClientAppSecret: []byte(req.ClientAppSecret),
	}

	result, err := h.identifyUser.IdentifyByIDToken(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toUserIdentityResponse(result)
	c.JSON(http.StatusOK, response)
}
