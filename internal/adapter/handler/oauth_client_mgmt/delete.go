package oauthclientmgmt

import (
	"net/http"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

// DeleteOAuthClient deletes an OAuth client
// @Summary Delete an OAuth client
// @Description Delete an OAuth client by client ID
// @Tags oauth-clients
// @Param id path string true "OAuth Client ID" example:"cli_1234567890abcdef"
// @Success 204 "OAuth client deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "OAuth client not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /oauth-clients/{id} [delete]
func (h *Handler) DeleteOAuthClient(c *gin.Context) {
	ctx := c.Request.Context()

	clientID := c.Param("id")
	if clientID == "" {
		err := merr.New(merr.ErrBadRequest, "client ID is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse client ID
	publicID, err := vo.ParseOAuthClientPublicID(clientID)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid client ID", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.DeleteOAuthClientRequest{
		ClientID: publicID,
	}

	err = h.oauthClientMgmt.DeleteOAuthClient(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
