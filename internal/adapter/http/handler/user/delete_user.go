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
