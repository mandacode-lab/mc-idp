package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/pool"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type GetPoolResponse struct {
	Pool PoolView `json:"pool"`
}

type GetPoolHandler struct {
	service pool.GetPoolService
}

func NewGetPoolHandler(service pool.GetPoolService) *GetPoolHandler {
	return &GetPoolHandler{
		service: service,
	}
}

func (h *GetPoolHandler) Handle(c *gin.Context) {
	poolID := c.Param("id")
	if poolID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pool id is required"})
		return
	}

	cmd := pool.GetPoolCmd{
		PoolID: apppool.PoolID(poolID),
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetPoolResponse{
		Pool: NewPoolFromApplication(result.Pool),
	})
}
