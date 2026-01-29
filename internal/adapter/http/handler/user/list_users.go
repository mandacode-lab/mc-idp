package user

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-mandacode/merr"
	appuser "github.com/mandacode-com/mandacode-idp/internal/application/user"
	"github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ListUsersRequest struct {
	SubjectContains *string `form:"subject_contains"`
	PoolID          *string `form:"pool_id"`
	Limit           int     `form:"limit" binding:"min=1,max=100"`
	Offset          int     `form:"offset" binding:"min=0"`
}

type ListUsersResponse struct {
	Users []UserView `json:"users"`
}

type UserView struct {
	Subject   string         `json:"subject"`
	PoolID    string         `json:"pool_id"`
	Providers []ProviderView `json:"providers"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type ListUsersHandler struct {
	service appuser.ListUsersService
}

func NewListUsersHandler(svc appuser.ListUsersService) *ListUsersHandler {
	return &ListUsersHandler{
		service: svc,
	}
}

func (h *ListUsersHandler) Handle(c *gin.Context) {
	var req ListUsersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(merr.New(merr.ErrBadRequest, "invalid request parameters", err))
		return
	}

	// Set default limit if not provided
	if req.Limit == 0 {
		req.Limit = 20
	}

	cmd := appuser.ListUsersCmd{
		Limit:  req.Limit,
		Offset: req.Offset,
	}

	if req.SubjectContains != nil {
		cmd.SubjectContains = req.SubjectContains
	}

	if req.PoolID != nil {
		poolID := pool.PoolID(*req.PoolID)
		cmd.PoolID = &poolID
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	users := make([]UserView, len(result.Users))
	for i, u := range result.Users {
		users[i] = UserView{
			Subject:   u.Subject,
			PoolID:    u.PoolID,
			Providers: convertProviders(u.Providers),
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, ListUsersResponse{
		Users: users,
	})
}
