package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/pool"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type DeletePoolHandler struct {
	service pool.DeletePoolService
}

func NewDeletePoolHandler(service pool.DeletePoolService) *DeletePoolHandler {
	return &DeletePoolHandler{
		service: service,
	}
}

func (h *DeletePoolHandler) Handle(c *gin.Context) {
	poolIDStr := c.Param("id")
	if poolIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pool id is required"})
		return
	}

	poolID, err := apppool.NewPoolID(poolIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
		return
	}

	cmd := pool.DeletePoolCmd{
		PoolID: poolID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
