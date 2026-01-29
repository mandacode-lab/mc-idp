package client

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appclient "github.com/mandacode-com/mandacode-idp/internal/application/client"
	"github.com/mandacode-com/mandacode-idp/internal/domain/client"
)

type UpdateClientRequest struct {
	Name      *string   `json:"name"`
	Audiences *[]string `json:"audiences"`
}

type UpdateClientResponse struct {
	Message string `json:"message"`
}

type UpdateClientHandler struct {
	service appclient.UpdateClientService
}

func NewUpdateClientHandler(svc appclient.UpdateClientService) *UpdateClientHandler {
	return &UpdateClientHandler{
		service: svc,
	}
}

func (h *UpdateClientHandler) Handle(c *gin.Context) {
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

	var req UpdateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request body", err))
		return
	}

	cmd := appclient.UpdateClientCmd{
		ID: clientID,
	}

	if req.Name != nil {
		name, err := client.NewClientName(*req.Name)
		if err != nil {
			_ = c.Error(merr.New(merr.ErrBadRequest, "invalid client name", err))
			return
		}
		cmd.Name = &name
	}

	if req.Audiences != nil {
		audiences := make([]client.Audience, len(*req.Audiences))
		for i, a := range *req.Audiences {
			aud, err := client.NewAudience(a)
			if err != nil {
				_ = c.Error(merr.New(merr.ErrBadRequest, "invalid audience", err))
				return
			}
			audiences[i] = aud
		}
		cmd.Audiences = &audiences
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, UpdateClientResponse{
		Message: "client updated",
	})
}
