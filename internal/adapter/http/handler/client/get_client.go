package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/client"
	appclient "github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type GetClientResponse struct {
	Client ClientView `json:"client"`
}

type GetClientHandler struct {
	service client.GetClientService
}

func NewGetClientHandler(service client.GetClientService) *GetClientHandler {
	return &GetClientHandler{
		service: service,
	}
}

func (h *GetClientHandler) Handle(c *gin.Context) {
	clientIDStr := c.Param("id")
	if clientIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "client id is required"})
		return
	}

	clientID, err := appclient.NewClientID(clientIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	cmd := client.GetClientCmd{
		ClientID: clientID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetClientResponse{
		Client: NewClientFromApplication(result.Client),
	})
}
