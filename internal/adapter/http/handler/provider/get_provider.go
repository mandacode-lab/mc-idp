package provider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/provider"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type GetProviderResponse struct {
	Provider ProviderView `json:"provider"`
}

type GetProviderHandler struct {
	service provider.GetProviderService
}

func NewGetProviderHandler(service provider.GetProviderService) *GetProviderHandler {
	return &GetProviderHandler{
		service: service,
	}
}

func (h *GetProviderHandler) Handle(c *gin.Context) {
	providerID := c.Param("id")
	if providerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provider id is required"})
		return
	}

	cmd := provider.GetProviderCmd{
		ProviderID: appprovider.ProviderID(providerID),
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetProviderResponse{
		Provider: NewProviderFromApplication(result.Provider),
	})
}
