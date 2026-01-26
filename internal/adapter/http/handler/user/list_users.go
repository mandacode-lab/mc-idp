package user

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mandacode-com/mandacode-idp/internal/application/user"
	apppool "github.com/mandacode-com/mandacode-idp/internal/domain/pool"
)

type ListUsersQuery struct {
	SubjectContains *string `form:"subject_contains"`
	PoolID          *string `form:"pool_id"`
	Limit           *int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset          *int    `form:"offset" binding:"omitempty,min=0"`
}

type ListUsersResponse struct {
	Users []UserView `json:"users"`
}

type ListUsersHandler struct {
	service user.ListUsersService
}

func NewListUsersHandler(service user.ListUsersService) *ListUsersHandler {
	return &ListUsersHandler{
		service: service,
	}
}

func (h *ListUsersHandler) Handle(c *gin.Context) {
	var query ListUsersQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set default values
	limit := 20
	offset := 0

	if query.Limit != nil {
		limit = *query.Limit
	}
	if query.Offset != nil {
		offset = *query.Offset
	}

	// Convert PoolID string to domain type
	var poolID *apppool.PoolID
	if query.PoolID != nil && *query.PoolID != "" {
		pid, err := apppool.NewPoolID(*query.PoolID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid pool id"})
			return
		}
		poolID = &pid
	}

	cmd := user.ListUsersCmd{
		SubjectContains: query.SubjectContains,
		PoolID:          poolID,
		Limit:           limit,
		Offset:          offset,
	}

	result, err := h.service.Execute(c.Request.Context(), cmd)
	if err != nil {
		_ = c.Error(err)
		return
	}

	users := make([]UserView, len(result.Users))
	for i, u := range result.Users {
		users[i] = NewUserFromApplication(u)
	}

	c.JSON(http.StatusOK, ListUsersResponse{
		Users: users,
	})
}
