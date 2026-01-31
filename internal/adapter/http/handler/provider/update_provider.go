package provider

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appprovider "github.com/mandacode-com/mandacode-idp/internal/application/provider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type UpdateProviderRequest struct {
	Name    *string `json:"name"`
	Enabled *bool   `json:"enabled"`
}

type UpdateProviderResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UpdateProviderHandler struct {
	service appprovider.UpdateProviderService
}

func NewUpdateProviderHandler(svc appprovider.UpdateProviderService) *UpdateProviderHandler {
	return &UpdateProviderHandler{
		service: svc,
	}
}

// Handle updates an existing provider
// @Summary Update provider
// @Description Update an existing provider with new configuration
// @Tags Provider
// @Accept json
// @Produce json
// @Param provider_id path string true "Provider ID"
// @Param request body UpdateProviderRequest true "Update provider request"
// @Success 200 {object} UpdateProviderResponse "Provider updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/providers/{provider_id} [put]
func (h *UpdateProviderHandler) Handle(c *gin.Context) {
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

	var req UpdateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := appprovider.UpdateProviderCmd{
		ProviderID: providerID,
	}

	if req.Name != nil {
		name, err := provider.NewProviderName(*req.Name)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider name", err))
			return
		}
		cmd.Name = &name
	}

	if req.Enabled != nil {
		cmd.Enabled = req.Enabled
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Provider

	c.JSON(http.StatusOK, UpdateProviderResponse{
		ID:        p.ID,
		Name:      p.Name,
		Type:      p.Type,
		Enabled:   p.Enabled,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	})
}
