package provider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/provider"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ListProvidersQuery struct {
	ProviderType *string `form:"provider_type"`
	NameContains *string `form:"name_contains"`
	Enabled      *bool   `form:"enabled"`
	Limit        *int    `form:"limit" binding:"omitempty,min=1"`
	Offset       *int    `form:"offset" binding:"omitempty,min=0"`
}

type ListProvidersResponse struct {
	Providers []ProviderView `json:"providers"`
}

type ListProvidersHandler struct {
	service provider.ListProvidersService
}

func NewListProvidersHandler(service provider.ListProvidersService) *ListProvidersHandler {
	return &ListProvidersHandler{
		service: service,
	}
}

func (h *ListProvidersHandler) Handle(c *gin.Context) {
	var query ListProvidersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values
	limit := 20
	offset := 0

	if query.Limit != nil {
		limit = *query.Limit
	}
	if query.Offset != nil {
		offset = *query.Offset
	}

	cmd := provider.ListProvidersCmd{
		Limit:  limit,
		Offset: offset,
	}

	if query.ProviderType != nil && *query.ProviderType != "" {
		providerType, err := appprovider.NewAuthProviderType(*query.ProviderType)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		cmd.ProviderType = &providerType
	}

	cmd.NameContains = query.NameContains
	cmd.Enabled = query.Enabled

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	providers := make([]ProviderView, len(result.Providers))
	for i, p := range result.Providers {
		providers[i] = NewProviderFromApplication(p)
	}

	c.JSON(http.StatusOK, ListProvidersResponse{
		Providers: providers,
	})
}
