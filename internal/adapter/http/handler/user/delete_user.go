package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type DeleteUserHandler struct {
	service user.DeleteUserService
}

func NewDeleteUserHandler(service user.DeleteUserService) *DeleteUserHandler {
	return &DeleteUserHandler{
		service: service,
	}
}

func (h *DeleteUserHandler) Handle(c *gin.Context) {
	userIDStr := c.Param("id")
	if userIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	userID, err := appuser.NewUserInternalID(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	cmd := user.DeleteUserCmd{
		UserID: userID,
	}

	if err := h.service.Execute(c.Request.Context(), cmd); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}
