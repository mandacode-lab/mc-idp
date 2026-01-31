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

// Handle retrieves a list of users
// @Summary List users
// @Description Retrieve a list of users with optional filtering
// @Tags User
// @Accept json
// @Produce json
// @Param subject_contains query string false "Filter users by subject containing this string"
// @Param pool_id query string false "Filter users by pool ID"
// @Param limit query int false "Maximum number of users to return (default: 20, min: 1, max: 100)"
// @Param offset query int false "Number of users to skip (min: 0)"
// @Success 200 {object} ListUsersResponse "Users retrieved successfully"
// @Failure 400 {object} merrmid.ErrorResponse "Bad request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /v1/users [get]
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
