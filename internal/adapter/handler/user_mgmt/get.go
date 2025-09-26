package usermgmt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type GetUserResponse struct {
	UserID    string    `json:"user_id" example:"usr_1234567890abcdef"`
	Nickname  string    `json:"nickname" example:"john_doe"`
	Email     string    `json:"email" example:"john@example.com"`
	Provider  string    `json:"provider" example:"google"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toGetUserResponse(result *in.UserResponse) *GetUserResponse {
	return &GetUserResponse{
		UserID:    result.UserInfo.UserID.String(),
		Nickname:  result.UserInfo.Nickname,
		Email:     result.UserInfo.Email,
		Provider:  result.UserInfo.Provider.String(),
		CreatedAt: result.UserInfo.CreatedAt,
		UpdatedAt: result.UserInfo.UpdatedAt,
	}
}

// GetUser retrieves user information
// @Summary Get user information
// @Description Get user information by user ID
// @Tags users
// @Produce json
// @Param id path string true "User ID" example:"usr_1234567890abcdef"
// @Success 200 {object} GetUserResponse "User information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "User not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /users/{id} [get]
func (h *Handler) GetUser(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.Param("id")
	if userID == "" {
		err := merr.New(merr.ErrBadRequest, "user ID is required", nil)
		_ = c.Error(err)
		return
	}

	// Parse user ID
	publicID, err := userval.ParsePublicID(userID)
	if err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid user ID", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.GetUserRequest{
		UserID: publicID,
	}

	result, err := h.userMgmt.GetUser(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toGetUserResponse(result)
	c.JSON(http.StatusOK, response)
}
