package pool

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type GetPoolResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Issuer      string    `json:"issuer"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type GetPoolHandler struct {
	service apppool.GetPoolService
}

func NewGetPoolHandler(svc apppool.GetPoolService) *GetPoolHandler {
	return &GetPoolHandler{
		service: svc,
	}
}

// Handle retrieves a pool by ID
// @Summary Get pool
// @Description Retrieve a pool by its ID
// @Tags Pool
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Success 200 {object} GetPoolResponse "Pool retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Pool not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id} [get]
func (h *GetPoolHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("pool_id")
	if poolIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "pool_id is required", nil))
		return
	}

	poolID := pool.PoolID(poolIDStr)

	cmd := apppool.GetPoolCmd{
		PoolID: poolID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	p := result.Pool

	c.JSON(http.StatusOK, GetPoolResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Issuer:      p.Issuer,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	})
}
