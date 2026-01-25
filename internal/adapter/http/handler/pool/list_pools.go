package pool

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/pool"
)

type ListPoolsQuery struct {
	NameContains *string `form:"name_contains"`
	Limit        *int    `form:"limit" binding:"omitempty,min=1"`
	Offset       *int    `form:"offset" binding:"omitempty,min=0"`
}

type ListPoolsResponse struct {
	Pools []PoolView `json:"pools"`
}

type ListPoolsHandler struct {
	service pool.ListPoolsService
}

func NewListPoolsHandler(service pool.ListPoolsService) *ListPoolsHandler {
	return &ListPoolsHandler{
		service: service,
	}
}

func (h *ListPoolsHandler) Handle(c *gin.Context) {
	var query ListPoolsQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values
	limit := 20
	offset := 0

	if query.Limit != nil {
		limit = *query.Limit
	}
	if query.Offset != nil {
		offset = *query.Offset
	}

	cmd := pool.ListPoolsCmd{
		NameContains: query.NameContains,
		Limit:        limit,
		Offset:       offset,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	pools := make([]PoolView, len(result.Pools))
	for i, p := range result.Pools {
		pools[i] = NewPoolFromApplication(p)
	}

	c.JSON(http.StatusOK, ListPoolsResponse{
		Pools: pools,
	})
}
