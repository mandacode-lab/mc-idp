package client

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ListClientsRequest struct {
	PoolID       *string `form:"pool_id"`
	NameContains *string `form:"name_contains"`
	Limit        int     `form:"limit" binding:"min=1,max=100"`
	Offset       int     `form:"offset" binding:"min=0"`
}

type ListClientsResponse struct {
	Clients []ClientView `json:"clients"`
	Total   int          `json:"total"`
}

type ClientView struct {
	PoolID    string    `json:"pool_id"`
	Name      string    `json:"name"`
	ClientID  string    `json:"client_id"`
	Audiences []string  `json:"audiences"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ListClientsHandler struct {
	service appclient.ListClientsService
}

func NewListClientsHandler(svc appclient.ListClientsService) *ListClientsHandler {
	return &ListClientsHandler{
		service: svc,
	}
}

func (h *ListClientsHandler) Handle(c *gin.Context) {
	var req ListClientsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request parameters", err))
		return
	}

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 20
	}

	cmd := appclient.ListClientsCmd{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.NameContains != nil {
		cmd.NameContains = req.NameContains
	}

	if req.PoolID != nil {
		poolID := pool.PoolID(*req.PoolID)
		cmd.PoolID = &poolID
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	clients := make([]ClientView, len(result.Clients))
	for i, cli := range result.Clients {
		clients[i] = ClientView{
			PoolID:    cli.PoolID,
			Name:      cli.Name,
			ClientID:  cli.ClientID,
			Audiences: cli.Audiences,
			CreatedAt: cli.CreatedAt,
			UpdatedAt: cli.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, ListClientsResponse{
		Clients: clients,
		Total:   result.Total,
	})
}
