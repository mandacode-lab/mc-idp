package provider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/application/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type DeleteProviderResponse struct {
	Message string `json:"message"`
}

type DeleteProviderHandler struct {
	service appprovider.DeleteProviderService
}

func NewDeleteProviderHandler(svc appprovider.DeleteProviderService) *DeleteProviderHandler {
	return &DeleteProviderHandler{
		service: svc,
	}
}

// Handle deletes a provider
// @Summary Delete provider
// @Description Delete a provider by its ID
// @Tags Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Success 200 {object} DeleteProviderResponse "Provider deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/providers/{provider_id} [delete]
func (h *DeleteProviderHandler) Handle(c *gin.Context) {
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

	cmd := appprovider.DeleteProviderCmd{
		ProviderID: providerID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteProviderResponse{
		Message: "provider deleted",
	})
}
