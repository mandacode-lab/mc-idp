package userselfmgmt

import (
	"net/http"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

// DeleteSelf allows a user to delete their own account
// @Summary Delete user account (self-service)
// @Description Delete a user account with client app authentication via query parameters
// @Tags user-self
// @Param id path string true "User ID" example:"usr_1234567890abcdef"
// @Param client_app_id query string true "Client App ID" example:"app_1234567890abcdef"
// @Param client_app_secret query string true "Client App Secret" example:"secret_xyz789abc123def456"
// @Success 204 "User account deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 401 {object} merrmid.ErrorResponse "Authentication failed"
// @Failure 403 {object} merrmid.ErrorResponse "User does not belong to this service"
// @Failure 404 {object} merrmid.ErrorResponse "User not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /user/{id} [delete]
func (h *Handler) DeleteSelf(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from path parameter
	userID := c.Param("id")
	if userID == "" {
		err := merr.New(merr.ErrBadRequest, "user ID is required", nil)
		_ = c.Error(err)
		return
	}

	// Get client credentials from query parameters
	clientAppID := c.Query("client_app_id")
	if clientAppID == "" {
		err := merr.New(merr.ErrBadRequest, "client_app_id is required", nil)
		_ = c.Error(err)
		return
	}

	clientAppSecret := c.Query("client_app_secret")
	if clientAppSecret == "" {
		err := merr.New(merr.ErrBadRequest, "client_app_secret is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse user ID
	publicID, err := vo.ParseUserPublicID(userID)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid user ID", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.DeleteSelfRequest{
		ClientAppID:     clientAppID,
		ClientAppSecret: []byte(clientAppSecret),
		UserID:          publicID,
	}

	err = h.userSelfMgmt.DeleteSelf(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
