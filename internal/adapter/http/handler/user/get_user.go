package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type GetUserResponse struct {
	User UserView `json:"user"`
}

type GetUserHandler struct {
	service user.GetUserService
}

func NewGetUserHandler(service user.GetUserService) *GetUserHandler {
	return &GetUserHandler{
		service: service,
	}
}

func (h *GetUserHandler) Handle(c *gin.Context) {
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user id is required"})
		return
	}

	cmd := user.GetUserCmd{
		UserID: appuser.UserInternalID(userID),
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetUserResponse{
		User: NewUserFromApplication(result.User),
	})
}
