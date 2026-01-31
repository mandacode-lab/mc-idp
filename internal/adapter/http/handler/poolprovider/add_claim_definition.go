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

type AddClaimDefinitionRequest struct {
	ClaimKey    string  `json:"claim_key" binding:"required"`
	ClaimTarget string  `json:"claim_target" binding:"required"`
	ClaimFormat *string `json:"claim_format"`
	Required    bool    `json:"required"`
}

type AddClaimDefinitionResponse struct {
	PoolID           string                         `json:"pool_id"`
	ProviderID       string                         `json:"provider_id"`
	Enabled          bool                           `json:"enabled"`
	ClaimDefinitions map[string]ClaimDefinitionView `json:"claim_definitions"`
	CreatedAt        string                         `json:"created_at"`
	UpdatedAt        string                         `json:"updated_at"`
}

type AddClaimDefinitionHandler struct {
	service apppoolprovider.AddClaimDefinitionService
}

func NewAddClaimDefinitionHandler(svc apppoolprovider.AddClaimDefinitionService) *AddClaimDefinitionHandler {
	return &AddClaimDefinitionHandler{
		service: svc,
	}
}

// Handle adds a claim definition to a pool provider
// @Summary Add claim definition
// @Description Add a claim definition to map provider claims to pool claims
// @Tags PoolProvider
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param provider_id path string true "Provider ID"
// @Param request body AddClaimDefinitionRequest true "Add claim definition request"
// @Success 201 {object} AddClaimDefinitionResponse "Claim definition added successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id}/providers/{provider_id}/claims [post]
func (h *AddClaimDefinitionHandler) Handle(c *gin.Context) {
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

	var req AddClaimDefinitionRequest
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

	claimKey, err := poolprovider.NewClaimKey(req.ClaimKey)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid claim_key", err))
		return
	}

	claimTarget, err := poolprovider.NewClaimTarget(req.ClaimTarget)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid claim_target", err))
		return
	}

	var claimFormat *poolprovider.ClaimFormat
	if req.ClaimFormat != nil {
		cf, err := poolprovider.NewClaimFormat(*req.ClaimFormat)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid claim_format", err))
			return
		}
		claimFormat = &cf
	}

	cmd := apppoolprovider.AddClaimDefinitionCmd{
		PoolID:      poolID,
		ProviderID:  providerID,
		ClaimKey:    claimKey,
		ClaimTarget: claimTarget,
		ClaimFormat: claimFormat,
		Required:    req.Required,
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

	c.JSON(http.StatusCreated, AddClaimDefinitionResponse{
		PoolID:           pp.PoolID,
		ProviderID:       pp.ProviderID,
		Enabled:          pp.Enabled,
		ClaimDefinitions: claimDefs,
		CreatedAt:        pp.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:        pp.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
