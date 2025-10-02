package userselfmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

type Handler struct {
	userSelfMgmt in.UserSelfMgmtUsecase
}

func NewHandler(userSelfMgmt in.UserSelfMgmtUsecase) *Handler {
	return &Handler{
		userSelfMgmt: userSelfMgmt,
	}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.DELETE("/:id", h.DeleteSelf)
}
