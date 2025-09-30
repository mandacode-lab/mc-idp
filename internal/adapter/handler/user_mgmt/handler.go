package usermgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

type Handler struct {
	userMgmt in.UserManagementUsecase
}

func NewHandler(userMgmt in.UserManagementUsecase) *Handler {
	return &Handler{
		userMgmt: userMgmt,
	}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	// Register both with and without trailing slash
	rg.GET("", h.ListUsers)
	rg.GET("/", h.ListUsers)

	// ID-based routes
	rg.PUT("/:id", h.UpdateUser)
	rg.GET("/:id", h.GetUser)
	rg.DELETE("/:id", h.DeleteUser)
}
