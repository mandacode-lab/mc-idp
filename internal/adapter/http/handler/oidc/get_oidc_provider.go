package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidc "github.com/mandacode-com/mandacode-idp/internal/application/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type GetOIDCProviderResponse struct {
	IssuerURL   string   `json:"issuer_url"`
	ClientID    string   `json:"client_id"`
	RedirectURI string   `json:"redirect_uri"`
	Scopes      []string `json:"scopes"`
}

type GetOIDCProviderHandler struct {
	service appoidc.GetOIDCProviderService
}

func NewGetOIDCProviderHandler(svc appoidc.GetOIDCProviderService) *GetOIDCProviderHandler {
	return &GetOIDCProviderHandler{
		service: svc,
	}
}

func (h *GetOIDCProviderHandler) Handle(c *gin.Context) {
	providerIDStr := c.Param("provider_id")
	if providerIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "provider_id is required", nil))
		return
	}

	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	cmd := appoidc.GetOIDCProviderCmd{
		ProviderID: providerID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	scopes := make([]string, len(result.Scopes))
	for i, s := range result.Scopes {
		scopes[i] = s.String()
	}

	c.JSON(http.StatusOK, GetOIDCProviderResponse{
		IssuerURL:   result.IssuerURL.String(),
		ClientID:    result.ClientID.String(),
		RedirectURI: result.RedirectURI.String(),
		Scopes:      scopes,
	})
}
