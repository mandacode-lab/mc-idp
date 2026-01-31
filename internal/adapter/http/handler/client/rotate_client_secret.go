package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type RotateClientSecretResponse struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

type RotateClientSecretHandler struct {
	service appclient.RotateClientSecretService
}

func NewRotateClientSecretHandler(svc appclient.RotateClientSecretService) *RotateClientSecretHandler {
	return &RotateClientSecretHandler{
		service: svc,
	}
}

// Handle rotates a client secret
// @Summary Rotate client secret
// @Description Rotate a client's secret and return the new secret
// @Tags Client
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {object} RotateClientSecretResponse "Client secret rotated successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/clients/{client_id}/rotate-secret [post]
func (h *RotateClientSecretHandler) Handle(c *gin.Context) {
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

	cmd := appclient.RotateClientSecretCmd{
		ClientID: clientID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, RotateClientSecretResponse{
		ClientID:     clientIDStr,
		ClientSecret: string(result.RawSecret),
	})
}
