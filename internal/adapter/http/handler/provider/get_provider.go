package provider

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appprovider "github.com/mandacode-lab/mc-idp/internal/application/provider"
	"github.com/mandacode-lab/mc-idp/internal/domain/provider"
)

type GetProviderResponse struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Type      string            `json:"type"`
	Enabled   bool              `json:"enabled"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
	OIDC      *OIDCProviderView `json:"oidc,omitempty"`
}

type GetProviderHandler struct {
	service appprovider.GetProviderService
}

func NewGetProviderHandler(svc appprovider.GetProviderService) *GetProviderHandler {
	return &GetProviderHandler{
		service: svc,
	}
}

// Handle retrieves a provider by ID
// @Summary Get provider
// @Description Retrieve a provider by its ID
// @Tags Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Success 200 {object} GetProviderResponse "Provider retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/providers/{provider_id} [get]
func (h *GetProviderHandler) Handle(c *gin.Context) {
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

	cmd := appprovider.GetProviderCmd{
		ProviderID: providerID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Provider

	c.JSON(http.StatusOK, GetProviderResponse{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Enabled:   p.Enabled,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		OIDC:      toOIDCProviderView(p.OIDC),
	})
}
