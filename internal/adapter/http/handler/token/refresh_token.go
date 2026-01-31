package token

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apptoken "github.com/mandacode-com/mandacode-idp/internal/application/token"
)

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenHandler struct {
	service apptoken.RefreshTokenService
}

func NewRefreshTokenHandler(svc apptoken.RefreshTokenService) *RefreshTokenHandler {
	return &RefreshTokenHandler{
		service: svc,
	}
}

// Handle refreshes the access token using a refresh token
// @Summary Refresh access token
// @Description Refresh the access token using a valid refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} RefreshTokenResponse "Token refreshed successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 401 {object} merrmid.ErrorResponse "Unauthorized"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/token/refresh [post]
func (h *RefreshTokenHandler) Handle(c *gin.Context) {
	var req RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := apptoken.RefreshTokenCmd{
		RefreshToken: req.RefreshToken,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, RefreshTokenResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
	})
}
