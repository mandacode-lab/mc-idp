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
	poolID := c.Param("id")
	if poolID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pool id is required"})
		return
	}

	cmd := pool.DeletePoolCmd{
		PoolID: apppool.PoolID(poolID),
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
