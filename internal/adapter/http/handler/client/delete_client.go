package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type DeleteClientResponse struct {
	Message string `json:"message"`
}

type DeleteClientHandler struct {
	service appclient.DeleteClientService
}

func NewDeleteClientHandler(svc appclient.DeleteClientService) *DeleteClientHandler {
	return &DeleteClientHandler{
		service: svc,
	}
}

// Handle deletes a client
// @Summary Delete client
// @Description Delete a client by its ID
// @Tags Client
// @Accept json
// @Produce json
// @Param client_id path string true "Client ID"
// @Success 200 {object} DeleteClientResponse "Client deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "Client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/clients/{client_id} [delete]
func (h *DeleteClientHandler) Handle(c *gin.Context) {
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

	cmd := appclient.DeleteClientCmd{
		ClientID: clientID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteClientResponse{
		Message: "client deleted",
	})
}
