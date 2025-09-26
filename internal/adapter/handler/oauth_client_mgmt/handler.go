package oauthclientmgmt

import (
	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
)

type Handler struct {
	oauthClientMgmt in.OAuthClientManagementUsecase
}

func NewHandler(oauthClientMgmt in.OAuthClientManagementUsecase) *Handler {
	return &Handler{
		oauthClientMgmt: oauthClientMgmt,
	}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/", h.CreateOAuthClient)
	rg.PUT("/:id", h.UpdateOAuthClient)
	rg.GET("/:id", h.GetOAuthClient)
	rg.DELETE("/:id", h.DeleteOAuthClient)
	rg.POST("/:id/rotate-dek", h.RotateDek)
	rg.GET("/", h.ListOAuthClients)
	rg.GET("/by-app", h.GetOAuthClientByAppID)
}
