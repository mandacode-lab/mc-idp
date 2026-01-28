package oidcauth

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidcauth "github.com/mandacode-com/mandacode-idp/internal/application/oidcauth"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthRequest struct {
	ClientID    string `json:"client_id" binding:"required"`
	PoolID      string `json:"pool_id" binding:"required"`
	ProviderID  string `json:"provider_id" binding:"required"`
	RedirectURI string `json:"redirect_uri" binding:"required"`
}

type InitOIDCAuthResponse struct {
	State string `json:"state"`
	Nonce string `json:"nonce"`
}

type InitOIDCAuthHandler struct {
	service appoidcauth.InitOIDCAuthService
}

func NewInitOIDCAuthHandler(svc appoidcauth.InitOIDCAuthService) *InitOIDCAuthHandler {
	return &InitOIDCAuthHandler{
		service: svc,
	}
}

func (h *InitOIDCAuthHandler) Handle(c *gin.Context) {
	var req InitOIDCAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	clientID, err := client.NewClientID(req.ClientID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
		return
	}

	poolID := pool.PoolID(req.PoolID)

	providerID, err := provider.NewProviderID(req.ProviderID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	redirectURI, err := provider.NewRedirectURI(req.RedirectURI)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid redirect_uri", err))
		return
	}

	cmd := appoidcauth.InitOIDCAuthCmd{
		ClientID:    clientID,
		PoolID:      poolID,
		ProviderID:  providerID,
		RedirectURI: redirectURI,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, InitOIDCAuthResponse{
		State: result.State,
		Nonce: result.Nonce,
	})
}
