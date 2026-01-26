package oidc

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/oidcauth"
	appclient "github.com/mandacode-com/mandacode-idp/internal/domain/client"
	appuser "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type CompleteOIDCAuthRequest struct {
	Code     string `json:"code" binding:"required"`
	State    string `json:"state" binding:"required"`
	ClientID string `json:"client_id" binding:"required"`
}

type CompleteOIDCAuthResponse struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	IDToken      string   `json:"id_token"`
	User         UserView `json:"user"`
}

type CompleteOIDCAuthHandler struct {
	service oidcauth.CompleteOIDCAuthService
}

func NewCompleteOIDCAuthHandler(service oidcauth.CompleteOIDCAuthService) *CompleteOIDCAuthHandler {
	return &CompleteOIDCAuthHandler{
		service: service,
	}
}

func (h *CompleteOIDCAuthHandler) Handle(c *gin.Context) {
	var req CompleteOIDCAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	clientID, err := appclient.NewClientID(req.ClientID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client id"})
		return
	}

	cmd := oidcauth.CompleteOIDCAuthCmd{
		Code:     req.Code,
		State:    req.State,
		ClientID: clientID,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, CompleteOIDCAuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		IDToken:      result.IDToken,
		User:         newUserViewFromDomain(&result.User),
	})
}

func newUserViewFromDomain(u *appuser.User) UserView {
	roles := make([]string, len(u.Roles()))
	for i, r := range u.Roles() {
		roles[i] = r.String()
	}

	return UserView{
		Subject:   u.Subject().String(),
		Roles:     roles,
		CreatedAt: u.CreatedAt(),
		UpdatedAt: u.UpdatedAt(),
	}
}
