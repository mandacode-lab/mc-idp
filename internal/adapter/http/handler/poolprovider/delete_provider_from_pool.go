package poolprovider

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppoolprovider "github.com/mandacode-com/mandacode-idp/internal/application/poolprovider"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/provider"
)

type DeleteProviderFromPoolResponse struct {
	Message string `json:"message"`
}

type DeleteProviderFromPoolHandler struct {
	service apppoolprovider.DeleteProviderFromPoolService
}

func NewDeleteProviderFromPoolHandler(svc apppoolprovider.DeleteProviderFromPoolService) *DeleteProviderFromPoolHandler {
	return &DeleteProviderFromPoolHandler{
		service: svc,
	}
}

// Handle removes a provider from a pool
// @Summary Delete provider from pool
// @Description Remove a provider from a pool
// @Tags PoolProvider
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param provider_id path string true "Provider ID"
// @Success 200 {object} DeleteProviderFromPoolResponse "Provider removed from pool successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Pool provider not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id}/providers/{provider_id} [delete]
func (h *DeleteProviderFromPoolHandler) Handle(c *gin.Context) {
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

	poolID := pool.PoolID(poolIDStr)
	providerID, err := provider.NewProviderID(providerIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid provider_id", err))
		return
	}

	cmd := apppoolprovider.DeleteProviderFromPoolCmd{
		PoolID:     poolID,
		ProviderID: providerID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteProviderFromPoolResponse{
		Message: "provider removed from pool",
	})
}
