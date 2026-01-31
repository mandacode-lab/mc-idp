package poolprovider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppoolprovider "github.com/mandacode-com/mandacode-idp/internal/application/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type UpdatePoolProviderRequest struct {
	Enabled *bool `json:"enabled"`
}

type UpdatePoolProviderResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type UpdatePoolProviderHandler struct {
	service apppoolprovider.UpdatePoolProviderService
}

func NewUpdatePoolProviderHandler(svc apppoolprovider.UpdatePoolProviderService) *UpdatePoolProviderHandler {
	return &UpdatePoolProviderHandler{
		service: svc,
	}
}

// Handle updates a pool provider configuration
// @Summary Update pool provider
// @Description Update the configuration of a provider in a pool
// @Tags PoolProvider
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param provider_id path string true "Provider ID"
// @Param request body UpdatePoolProviderRequest true "Update pool provider request"
// @Success 200 {object} UpdatePoolProviderResponse "Pool provider updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Pool provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id}/providers/{provider_id} [put]
func (h *UpdatePoolProviderHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("pool_id")
	if poolIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "pool_id is required", nil))
		return
	}

	providerIDStr := c.Param("provider_id")
	if providerIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "provider_id is required", nil))
		return
	}

	var req UpdatePoolProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	poolID := pool.PoolID(poolIDStr)
	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	cmd := apppoolprovider.UpdatePoolProviderCmd{
		PoolID:     poolID,
		ProviderID: providerID,
		Enabled:    req.Enabled,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	pp := result.PoolProvider

	claimDefs := make(map[string]ClaimDefinitionView)
	for k, v := range pp.ClaimDefinitions {
		claimDefs[k] = ClaimDefinitionView{
			ClaimKey:    v.ClaimKey,
			ClaimTarget: v.ClaimTarget,
			ClaimFormat: v.ClaimFormat,
			Required:    v.Required,
		}
	}

	c.JSON(http.StatusOK, UpdatePoolProviderResponse{
		PoolID:           pp.PoolID,
		ProviderID:       pp.ProviderID,
		Enabled:          pp.Enabled,
		ClaimDefinitions: claimDefs,
		CreatedAt:        pp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        pp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
