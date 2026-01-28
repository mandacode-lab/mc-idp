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
