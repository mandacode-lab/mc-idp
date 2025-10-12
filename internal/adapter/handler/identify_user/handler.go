package identifyuser

import (
	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

type Handler struct {
	identifyUser in.IdentifyUserUsecase
}

func NewHandler(identifyUser in.IdentifyUserUsecase) *Handler {
	return &Handler{
		identifyUser: identifyUser,
	}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.GET("/auth-url", h.GetAuthURL)
	rg.POST("/code", h.IdentifyByCode)
	rg.GET("/token", h.IdentifyByToken)
	rg.POST("/id-token", h.IdentifyByIDToken)
}
