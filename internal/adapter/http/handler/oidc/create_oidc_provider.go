package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type CreateOIDCProviderRequest struct {
	Name         string   `json:"name" binding:"required"`
	IssuerURL    string   `json:"issuer_url" binding:"required,url"`
	ClientID     string   `json:"client_id" binding:"required"`
	ClientSecret string   `json:"client_secret" binding:"required"`
	RedirectURI  string   `json:"redirect_uri" binding:"required,url"`
	Scopes       []string `json:"scopes" binding:"required"`
}

type CreateOIDCProviderResponse struct {
	Provider ProviderView `json:"provider"`
}

type CreateOIDCProviderHandler struct {
	service oidc.CreateOIDCProviderService
}

func NewCreateOIDCProviderHandler(service oidc.CreateOIDCProviderService) *CreateOIDCProviderHandler {
	return &CreateOIDCProviderHandler{
		service: service,
	}
}

func (h *CreateOIDCProviderHandler) Handle(c *gin.Context) {
	var req CreateOIDCProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Convert scopes to domain type
	scopes := make([]provider.Scope, len(req.Scopes))
	for i, s := range req.Scopes {
		scopes[i] = provider.Scope(s)
	}

	cmd := oidc.CreateOIDCProviderCmd{
		Name:         provider.ProviderName(req.Name),
		IssuerURL:    provider.IssuerURL(req.IssuerURL),
		ClientID:     provider.ClientID(req.ClientID),
		ClientSecret: provider.EncryptedClientSecret(req.ClientSecret),
		RedirectURI:  provider.RedirectURI(req.RedirectURI),
		Scopes:       scopes,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, CreateOIDCProviderResponse{
		Provider: NewProviderFromApplication(result.Provider),
	})
}
