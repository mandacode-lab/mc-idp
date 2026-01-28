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
