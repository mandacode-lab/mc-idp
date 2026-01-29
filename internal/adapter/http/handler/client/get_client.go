package client

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type GetClientResponse struct {
	PoolID    string    `json:"pool_id"`
	Name      string    `json:"name"`
	ClientID  string    `json:"client_id"`
	Audiences []string  `json:"audiences"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type GetClientHandler struct {
	service appclient.GetClientService
}

func NewGetClientHandler(svc appclient.GetClientService) *GetClientHandler {
	return &GetClientHandler{
		service: svc,
	}
}

func (h *GetClientHandler) Handle(c *gin.Context) {
	clientIDStr := c.Param("client_id")
	if clientIDStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "client_id is required", nil))
		return
	}

	clientID, err := client.NewClientID(clientIDStr)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client_id", err))
		return
	}

	cmd := appclient.GetClientCmd{
		ClientID: clientID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	cli := result.Client

	c.JSON(http.StatusOK, GetClientResponse{
		PoolID:    cli.PoolID,
		Name:      cli.Name,
		ClientID:  cli.ClientID,
		Audiences: cli.Audiences,
		CreatedAt: cli.CreatedAt,
		UpdatedAt: cli.UpdatedAt,
	})
}
