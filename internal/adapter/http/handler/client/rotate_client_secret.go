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
