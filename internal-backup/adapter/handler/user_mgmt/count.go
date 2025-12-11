package usermgmt

import (
	"github.com/gin-gonic/gin"
)

type CountUsersResponse struct {
	Count int `json:"count"`
}

func toCountUsersResponse(count int) CountUsersResponse {
	return CountUsersResponse{
		Count: count,
	}
}

// CountUsers
// @Summary Get user count
// @Description Get the number of users in the system
// @Tags users
// @Produce json
// @Success 200 {object} GetUserResponse "Number of users"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /users/count [get]
func (h *Handler) CountUsers(c *gin.Context) {
	ctx := c.Request.Context()

	count, err := h.userMgmt.CountUsers(ctx)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(200, toCountUsersResponse(count))
}
