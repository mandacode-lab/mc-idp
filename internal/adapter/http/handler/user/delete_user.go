package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appuser "github.com/mandacode-com/mandacode-idp/internal/application/user"
	userdomain "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type DeleteUserResponse struct {
	Message string `json:"message"`
}

type DeleteUserHandler struct {
	service appuser.DeleteUserService
}

func NewDeleteUserHandler(svc appuser.DeleteUserService) *DeleteUserHandler {
	return &DeleteUserHandler{
		service: svc,
	}
}

// Handle deletes a user
// @Summary Delete user
// @Description Delete a user by their subject
// @Tags User
// @Accept json
// @Produce json
// @Param subject path string true "User subject"
// @Success 200 {object} DeleteUserResponse "User deleted successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 404 {object} merrmid.ErrorResponse "User not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/users/{subject} [delete]
func (h *DeleteUserHandler) Handle(c *gin.Context) {
	subjectStr := c.Param("subject")
	if subjectStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "subject is required", nil))
		return
	}

	subject := userdomain.Subject(subjectStr)

	cmd := appuser.DeleteUserCmd{
		Subject: subject,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, DeleteUserResponse{
		Message: "user deleted",
	})
}
