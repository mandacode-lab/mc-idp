package usermgmt

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type UpdateUserRequest struct {
	Nickname *string `json:"nickname,omitempty"`
	Email    *string `json:"email,omitempty"`
}

type UpdateUserResponse struct {
	UserID    string    `json:"user_id" example:"usr_1234567890abcdef"`
	Nickname  string    `json:"nickname" example:"john_doe"`
	Email     string    `json:"email" example:"john@example.com"`
	Provider  string    `json:"provider" example:"google"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

func toUpdateUserResponse(result *in.UserResponse) *UpdateUserResponse {
	return &UpdateUserResponse{
		UserID:    result.UserInfo.UserID.String(),
		Nickname:  result.UserInfo.Nickname,
		Email:     result.UserInfo.Email,
		Provider:  result.UserInfo.Provider.String(),
		CreatedAt: result.UserInfo.CreatedAt,
		UpdatedAt: result.UserInfo.UpdatedAt,
	}
}

// UpdateUser updates user information
// @Summary Update user information
// @Description Update user's nickname and/or email
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID" example:"usr_1234567890abcdef"
// @Param request body UpdateUserRequest true "User update request"
// @Success 200 {object} UpdateUserResponse "Updated user information"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 404 {object} merrmid.ErrorResponse "User not found"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /users/{id} [put]
func (h *Handler) UpdateUser(c *gin.Context) {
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

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err := merr.New(merr.ErrBadRequest, "invalid request body", err)
		_ = c.Error(err)
		return
	}

	usecaseReq := &in.UpdateUserRequest{
		UserID:   publicID,
		Nickname: req.Nickname,
		Email:    req.Email,
	}

	result, err := h.userMgmt.UpdateUser(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toUpdateUserResponse(result)
	c.JSON(http.StatusOK, response)
}
