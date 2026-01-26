package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/oidcauth"
	appclient "github.com/mandacode-com/mandacode-idp/internal/domain/client"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type InitOIDCAuthRequest struct {
	ClientID     string  `json:"client_id" binding:"required"`
	PoolID       string  `json:"pool_id" binding:"required"`
	ProviderID   string  `json:"provider_id" binding:"required"`
	CodeVerifier *string `json:"code_verifier"`
	RedirectURI  string  `json:"redirect_uri" binding:"required"`
}

type InitOIDCAuthResponse struct {
	State string `json:"state"`
	Nonce string `json:"nonce"`
}

type InitOIDCAuthHandler struct {
	service oidcauth.InitOIDCAuthService
}

func NewInitOIDCAuthHandler(service oidcauth.InitOIDCAuthService) *InitOIDCAuthHandler {
	return &InitOIDCAuthHandler{
		service: service,
	}
}

func (h *InitOIDCAuthHandler) Handle(c *gin.Context) {
	var req InitOIDCAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	clientID, err := appclient.NewClientID(req.ClientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
		return
	}

	poolID, err := apppool.NewPoolID(req.PoolID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
		return
	}

	providerID, err := appprovider.NewProviderID(req.ProviderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid provider id"})
		return
	}

	var codeVerifier *string
	if req.CodeVerifier != nil {
		codeVerifier = req.CodeVerifier
	}

	redirectURI, err := appprovider.NewRedirectURI(req.RedirectURI)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid redirect uri"})
		return
	}

	cmd := oidcauth.InitOIDCAuthCmd{
		ClientID:     clientID,
		PoolID:       poolID,
		ProviderID:   providerID,
		CodeVerifier: codeVerifier,
		RedirectURI:  redirectURI,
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
