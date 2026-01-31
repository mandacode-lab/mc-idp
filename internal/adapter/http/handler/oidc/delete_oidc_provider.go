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

// Handle deletes an OIDC provider
// @Summary Delete OIDC provider
// @Description Delete an OIDC provider by its ID
// @Tags OIDC Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Success 200 {object} DeleteOIDCProviderResponse "OIDC provider deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "OIDC provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/oidc-providers/{provider_id} [delete]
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
