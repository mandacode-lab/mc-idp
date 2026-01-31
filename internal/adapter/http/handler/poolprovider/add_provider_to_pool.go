package poolprovider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppoolprovider "github.com/mandacode-com/mandacode-idp/internal/application/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type AddProviderToPoolRequest struct {
	PoolID     string `json:"pool_id" binding:"required"`
	ProviderID string `json:"provider_id" binding:"required"`
	Enabled    bool   `json:"enabled"`
}

type AddProviderToPoolResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type ClaimDefinitionView struct {
	ClaimKey    string `json:"claim_key"`
	ClaimTarget string `json:"claim_target"`
	ClaimFormat string `json:"claim_format"`
	Required    bool   `json:"required"`
}

type AddProviderToPoolHandler struct {
	service apppoolprovider.AddProviderToPoolService
}

func NewAddProviderToPoolHandler(svc apppoolprovider.AddProviderToPoolService) *AddProviderToPoolHandler {
	return &AddProviderToPoolHandler{
		service: svc,
	}
}

// Handle adds a provider to a pool
// @Summary Add provider to pool
// @Description Add an authentication provider to a pool
// @Tags PoolProvider
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param request body AddProviderToPoolRequest true "Add provider to pool request"
// @Success 201 {object} AddProviderToPoolResponse "Provider added to pool successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id}/providers [post]
func (h *AddProviderToPoolHandler) Handle(c *gin.Context) {
	var req AddProviderToPoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	poolID := pool.PoolID(req.PoolID)
	providerID, err := provider.NewProviderID(req.ProviderID)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	cmd := apppoolprovider.AddProviderToPoolCmd{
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

	c.JSON(http.StatusCreated, AddProviderToPoolResponse{
		PoolID:           pp.PoolID,
		ProviderID:       pp.ProviderID,
		Enabled:          pp.Enabled,
		ClaimDefinitions: claimDefs,
		CreatedAt:        pp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        pp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
