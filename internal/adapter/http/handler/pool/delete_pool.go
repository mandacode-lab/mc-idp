package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	apppool "github.com/mandacode-com/mandacode-idp/internal/application/pool"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type DeletePoolResponse struct {
	Message string `json:"message"`
}

type DeletePoolHandler struct {
	service apppool.DeletePoolService
}

func NewDeletePoolHandler(svc apppool.DeletePoolService) *DeletePoolHandler {
	return &DeletePoolHandler{
		service: svc,
	}
}

// Handle deletes a pool
// @Summary Delete pool
// @Description Delete a pool by its ID
// @Tags Pool
// @Accept json
// @Produce json
// @Param pool_id path string true "Pool ID"
// @Success 200 {object} DeletePoolResponse "Pool deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Pool not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/pools/{pool_id} [delete]
func (h *DeletePoolHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("pool_id")
	if poolIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "pool_id is required", nil))
		return
	}

	poolID := pool.PoolID(poolIDStr)

	cmd := apppool.DeletePoolCmd{
		PoolID: poolID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeletePoolResponse{
		Message: "pool deleted",
	})
}
