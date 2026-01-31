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

// Handle retrieves a client by ID
// @Summary Get client
// @Description Retrieve a client by its ID
// @Tags Client
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {object} GetClientResponse "Client retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/clients/{client_id} [get]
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
