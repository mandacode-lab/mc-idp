package pool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type UpdatePoolRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Issuer      *string `json:"issuer"`
}

type UpdatePoolResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Issuer      string    `json:"issuer"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdatePoolHandler struct {
	service apppool.UpdatePoolService
}

func NewUpdatePoolHandler(svc apppool.UpdatePoolService) *UpdatePoolHandler {
	return &UpdatePoolHandler{
		service: svc,
	}
}

// Handle updates an existing pool
// @Summary Update pool
// @Description Update an existing pool with new configuration
// @Tags Pool
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Param request body UpdatePoolRequest true "Update pool request"
// @Success 200 {object} UpdatePoolResponse "Pool updated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Pool not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id} [put]
func (h *UpdatePoolHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("pool_id")
	if poolIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "pool_id is required", nil))
		return
	}

	var req UpdatePoolRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	poolID := pool.PoolID(poolIDStr)

	cmd := apppool.UpdatePoolCmd{
		PoolID: poolID,
	}

	if req.Name != nil {
		name, err := pool.NewPoolName(*req.Name)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool name", err))
			return
		}
		cmd.Name = &name
	}

	if req.Description != nil {
		description, err := pool.NewPoolDescription(*req.Description)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool description", err))
			return
		}
		cmd.Description = &description
	}

	if req.Issuer != nil {
		issuer, err := pool.NewIssuer(*req.Issuer)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid pool issuer", err))
			return
		}
		cmd.Issuer = &issuer
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Pool

	c.JSON(http.StatusOK, UpdatePoolResponse{
		ID:          p.PoolID().String(),
		Name:        p.Name().String(),
		Description: p.Description().String(),
		Issuer:      p.Issuer().String(),
		CreatedAt:   p.CreatedAt(),
		UpdatedAt:   p.UpdatedAt(),
	})
}
