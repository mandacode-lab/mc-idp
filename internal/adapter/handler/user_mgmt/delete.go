package usermgmt

import (
	"net/http"

	"github.com/gin-gonic/gin"
	vo "github.com/mandacode-com/mandacode-idp/internal/domain/value_object"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
	_ "github.com/mandacode-com/merr/middleware"
)

// DeleteUser deletes a user
// @Summary Delete a user
// @Description Delete a user by user ID
// @Tags users
// @Param id path string true "User ID" example:"usr_1234567890abcdef"
// @Success 204 "User deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "User not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /users/{id} [delete]
func (h *Handler) DeleteUser(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.Param("id")
	if userID == "" {
		err := merr.New(merr.ErrBadRequest, "user ID is required", nil)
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

	usecaseReq := &in.DeleteUserRequest{
		UserID: publicID,
	}

	err = h.userMgmt.DeleteUser(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
