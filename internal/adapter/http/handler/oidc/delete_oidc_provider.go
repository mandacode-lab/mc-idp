package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appoidc "github.com/mandacode-com/mandacode-idp/internal/application/oidc"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type DeleteOIDCProviderResponse struct {
	Message string `json:"message"`
}

type DeleteOIDCProviderHandler struct {
	service appoidc.DeleteOIDCProviderService
}

func NewDeleteOIDCProviderHandler(svc appoidc.DeleteOIDCProviderService) *DeleteOIDCProviderHandler {
	return &DeleteOIDCProviderHandler{
		service: svc,
	}
}

func (h *DeleteOIDCProviderHandler) Handle(c *gin.Context) {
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

	cmd := appoidc.DeleteOIDCProviderCmd{
		ProviderID: providerID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteOIDCProviderResponse{
		Message: "OIDC provider deleted",
	})
}
