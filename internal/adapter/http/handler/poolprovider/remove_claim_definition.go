package poolprovider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppoolprovider "github.com/mandacode-com/mandacode-idp/internal/application/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type RemoveClaimDefinitionResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type RemoveClaimDefinitionHandler struct {
	service apppoolprovider.RemoveClaimDefinitionService
}

func NewRemoveClaimDefinitionHandler(svc apppoolprovider.RemoveClaimDefinitionService) *RemoveClaimDefinitionHandler {
	return &RemoveClaimDefinitionHandler{
		service: svc,
	}
}

// Handle removes a claim definition from a pool provider
// @Summary Remove claim definition
// @Description Remove a claim definition from a pool provider
// @Tags PoolProvider
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param provider_id path string true "Provider ID"
// @Param claim_key path string true "Claim Key"
// @Success 200 {object} RemoveClaimDefinitionResponse "Claim definition removed successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Claim definition not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id}/providers/{provider_id}/claims/{claim_key} [delete]
func (h *RemoveClaimDefinitionHandler) Handle(c *gin.Context) {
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

	claimKeyStr := c.Param("claim_key")
	if claimKeyStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "claim_key is required", nil))
		return
	}

	poolID := pool.PoolID(poolIDStr)
	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	claimKey, err := poolprovider.NewClaimKey(claimKeyStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid claim_key", err))
		return
	}

	cmd := apppoolprovider.RemoveClaimDefinitionCmd{
		PoolID:     poolID,
		ProviderID: providerID,
		ClaimKey:   claimKey,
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

	c.JSON(http.StatusOK, RemoveClaimDefinitionResponse{
		PoolID:           pp.PoolID,
		ProviderID:       pp.ProviderID,
		Enabled:          pp.Enabled,
		ClaimDefinitions: claimDefs,
		CreatedAt:        pp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        pp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
