package user

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appuser "github.com/mandacode-com/mandacode-idp/internal/application/user"
	userdomain "github.com/mandacode-com/mandacode-idp/internal/domain/user"
)

type GetUserResponse struct {
	Subject   string         `json:"subject"`
	PoolID    string         `json:"pool_id"`
	Providers []ProviderView `json:"providers"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type ProviderView struct {
	ProviderID  string `json:"provider_id"`
	ProviderUID string `json:"provider_uid"`
}

type GetUserHandler struct {
	service appuser.GetUserService
}

func NewGetUserHandler(svc appuser.GetUserService) *GetUserHandler {
	return &GetUserHandler{
		service: svc,
	}
}

func (h *GetUserHandler) Handle(c *gin.Context) {
	subjectStr := c.Param("subject")
	if subjectStr == "" {
		_ = c.Error(merr.New(merr.ErrBadRequest, "subject is required", nil))
		return
	}

	subject := userdomain.Subject(subjectStr)

	cmd := appuser.GetUserCmd{
		Subject: subject,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, GetUserResponse{
		Subject:   result.User.Subject,
		PoolID:    result.User.PoolID,
		Providers: convertProviders(result.User.Providers),
		CreatedAt: result.User.CreatedAt,
		UpdatedAt: result.User.UpdatedAt,
	})
}

func convertProviders(providers []appuser.ProviderView) []ProviderView {
	views := make([]ProviderView, len(providers))
	for i, p := range providers {
		views[i] = ProviderView{
			ProviderID:  p.ProviderID,
			ProviderUID: p.ProviderUID,
		}
	}
	return views
}
