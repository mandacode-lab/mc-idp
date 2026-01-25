package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/client"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ListClientsQuery struct {
	PoolID       *string `form:"pool_id"`
	NameContains *string `form:"name_contains"`
	Limit        *int    `form:"limit" binding:"omitempty,min=1"`
	Offset       *int    `form:"offset" binding:"omitempty,min=0"`
}

type ListClientsResponse struct {
	Clients []ClientView `json:"clients"`
	Total   int          `json:"total"`
}

type ListClientsHandler struct {
	service client.ListClientsService
}

func NewListClientsHandler(service client.ListClientsService) *ListClientsHandler {
	return &ListClientsHandler{
		service: service,
	}
}

func (h *ListClientsHandler) Handle(c *gin.Context) {
	var query ListClientsQuery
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

	// Convert PoolID string to domain type
	var poolID *apppool.PoolID
	if query.PoolID != nil && *query.PoolID != "" {
		pid, err := apppool.NewPoolID(*query.PoolID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
			return
		}
		poolID = &pid
	}

	cmd := client.ListClientsCmd{
		PoolID:       poolID,
		NameContains: query.NameContains,
		Limit:        limit,
		Offset:       offset,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	clients := make([]ClientView, len(result.Clients))
	for i, c := range result.Clients {
		clients[i] = NewClientFromApplication(c)
	}

	c.JSON(http.StatusOK, ListClientsResponse{
		Clients: clients,
		Total:   result.Total,
	})
}
