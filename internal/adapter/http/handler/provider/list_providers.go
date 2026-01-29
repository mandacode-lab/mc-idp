package provider

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/application/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type ListProvidersRequest struct {
	ProviderType *string `form:"provider_type"`
	NameContains *string `form:"name_contains"`
	Enabled      *bool   `form:"enabled"`
	Limit        int     `form:"limit" binding:"min=1,max=100"`
	Offset       int     `form:"offset" binding:"min=0"`
}

type ListProvidersResponse struct {
	Providers []ProviderView `json:"providers"`
}

type ProviderView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListProvidersHandler struct {
	service appprovider.ListProvidersService
}

func NewListProvidersHandler(svc appprovider.ListProvidersService) *ListProvidersHandler {
	return &ListProvidersHandler{
		service: svc,
	}
}

func (h *ListProvidersHandler) Handle(c *gin.Context) {
	var req ListProvidersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request parameters", err))
		return
	}

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 20
	}

	cmd := appprovider.ListProvidersCmd{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.NameContains != nil {
		cmd.NameContains = req.NameContains
	}

	if req.ProviderType != nil {
		providerType, err := provider.NewAuthProviderType(*req.ProviderType)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_type", err))
			return
		}
		cmd.ProviderType = &providerType
	}

	if req.Enabled != nil {
		cmd.Enabled = req.Enabled
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	providers := make([]ProviderView, len(result.Providers))
	for i, p := range result.Providers {
		providers[i] = ProviderView{
			ID:        p.ID,
			Name:      p.Name,
			Type:      p.Type,
			Enabled:   p.Enabled,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, ListProvidersResponse{
		Providers: providers,
	})
}
