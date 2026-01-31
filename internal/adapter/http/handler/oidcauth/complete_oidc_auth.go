package oidcauth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidcauth "github.com/mandacode-com/mandacode-idp/internal/application/oidcauth"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type CompleteOIDCAuthRequest struct {
	Code     string `json:"code" binding:"required"`
	State    string `json:"state" binding:"required"`
	ClientID string `json:"client_id" binding:"required"`
}

type CompleteOIDCAuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
}

type CompleteOIDCAuthHandler struct {
	service appoidcauth.CompleteOIDCAuthService
}

func NewCompleteOIDCAuthHandler(svc appoidcauth.CompleteOIDCAuthService) *CompleteOIDCAuthHandler {
	return &CompleteOIDCAuthHandler{
		service: svc,
	}
}

// Handle completes the OIDC authentication flow
// @Summary Complete OIDC authentication
// @Description Complete the OIDC authentication flow and exchange the authorization code for tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param request body CompleteOIDCAuthRequest true "Complete OIDC auth request"
// @Success 200 {object} CompleteOIDCAuthResponse "OIDC authentication completed successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 401 {object} merrmid.ErrorResponse "Unauthorized"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/oidc/complete [post]
func (h *CompleteOIDCAuthHandler) Handle(c *gin.Context) {
	var req CompleteOIDCAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	clientID, err := client.NewClientID(req.ClientID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
		return
	}

	cmd := appoidcauth.CompleteOIDCAuthCmd{
		Code:     req.Code,
		State:    req.State,
		ClientID: clientID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, CompleteOIDCAuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
	})
}
