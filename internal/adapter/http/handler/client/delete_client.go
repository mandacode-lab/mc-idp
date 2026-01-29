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
