package client

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type CreateClientRequest struct {
	PoolID    string   `json:"pool_id" binding:"required"`
	Name      string   `json:"name" binding:"required"`
	Audiences []string `json:"audiences" binding:"required"`
}

type CreateClientResponse struct {
	PoolID       string    `json:"pool_id"`
	Name         string    `json:"name"`
	ClientID     string    `json:"client_id"`
	ClientSecret string    `json:"client_secret"`
	Audiences    []string  `json:"audiences"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateClientHandler struct {
	service appclient.CreateClientService
}

func NewCreateClientHandler(svc appclient.CreateClientService) *CreateClientHandler {
	return &CreateClientHandler{
		service: svc,
	}
}

// Handle creates a new client
// @Summary Create client
// @Description Create a new client with the specified configuration
// @Tags Client
// @Accept json
// @Produce json
// @Param request body CreateClientRequest true "Create client request"
// @Success 201 {object} CreateClientResponse "Client created successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/clients [post]
func (h *CreateClientHandler) Handle(c *gin.Context) {
	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	name, err := client.NewClientName(req.Name)
	if err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client name", err))
		return
	}

	audiences := make([]client.Audience, len(req.Audiences))
	for i, a := range req.Audiences {
		aud, err := client.NewAudience(a)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid audience", err))
			return
		}
		audiences[i] = aud
	}

	cmd := appclient.CreateClientCmd{
		PoolID:    pool.PoolID(req.PoolID),
		Name:      name,
		Audiences: audiences,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	cli := result.Client

	c.JSON(http.StatusCreated, CreateClientResponse{
		PoolID:       cli.PoolID,
		Name:         cli.Name,
		ClientID:     cli.ClientID,
		ClientSecret: string(result.RawSecret),
		Audiences:    cli.Audiences,
		CreatedAt:    cli.CreatedAt,
		UpdatedAt:    cli.UpdatedAt,
	})
}
