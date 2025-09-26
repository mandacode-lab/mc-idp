package usermgmt

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	sharedval "github.com/mandacode-com/mandacode-idp/internal/domain/shared_val"
	userval "github.com/mandacode-com/mandacode-idp/internal/domain/user/value"
	"github.com/mandacode-com/mandacode-idp/internal/port/in"
	"github.com/mandacode-com/merr"
)

type SingleUserResponse struct {
	UserID    string    `json:"user_id" example:"usr_1234567890abcdef"`
	Nickname  string    `json:"nickname" example:"john_doe"`
	Email     string    `json:"email" example:"john@example.com"`
	Provider  string    `json:"provider" example:"google"`
	CreatedAt time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

type ListUsersResponse struct {
	Users []SingleUserResponse `json:"users"`
	Total int                  `json:"total"`
}

func toSingleUserResponse(info in.UserInfo) SingleUserResponse {
	return SingleUserResponse{
		UserID:    info.UserID.String(),
		Nickname:  info.Nickname,
		Email:     info.Email,
		Provider:  info.Provider.String(),
		CreatedAt: info.CreatedAt,
		UpdatedAt: info.UpdatedAt,
	}
}

func toListUsersResponse(result *in.ListUserResponse) *ListUsersResponse {
	users := make([]SingleUserResponse, len(result.Users))
	for i, userResp := range result.Users {
		users[i] = toSingleUserResponse(userResp.UserInfo)
	}
	return &ListUsersResponse{
		Users: users,
		Total: result.Total,
	}
}

// ListUsers lists all users with optional filtering
// @Summary List users
// @Description List all users with optional filtering by service, provider, etc.
// @Tags users
// @Produce json
// @Param service_id query string false "Service ID for filtering"
// @Param provider query string false "Provider for filtering (google, facebook, etc.)"
// @Param provider_id query string false "Provider ID for filtering"
// @Param limit query int false "Limit number of results (default: 20)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Param order query string false "Order by field (created_at, updated_at) (default: created_at)"
// @Success 200 {object} ListUsersResponse "List of users"
// @Failure 400 {object} merrmid.ErrorResponse "Invalid request"
// @Failure 500 {object} merrmid.ErrorResponse "Internal server error"
// @Router /users [get]
func (h *Handler) ListUsers(c *gin.Context) {
	ctx := c.Request.Context()

	// Parse query parameters
	usecaseReq := &in.ListUserRequest{
		Limit:  20, // default limit
		Offset: 0,  // default offset
		Order:  "created_at",
	}

	// Parse service_id
	if serviceIDStr := c.Query("service_id"); serviceIDStr != "" {
		if serviceIDStr == "" {
			err := merr.New(merr.ErrBadRequest, "service ID cannot be empty", nil)
			_ = c.Error(err)
			return
		}
		serviceID := sharedval.NewServiceID(serviceIDStr)
		usecaseReq.ServiceID = &serviceID
	}

	// Parse provider
	if providerStr := c.Query("provider"); providerStr != "" {
		provider, err := sharedval.NewProvider(providerStr)
		if err != nil {
			err := merr.New(merr.ErrBadRequest, "invalid provider", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Provider = &provider
	}

	// Parse provider_id
	if providerIDStr := c.Query("provider_id"); providerIDStr != "" {
		providerID, err := userval.ParseProviderID(providerIDStr)
		if err != nil {
			err := merr.New(merr.ErrBadRequest, "invalid provider ID", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.ProviderID = &providerID
	}

	// Parse limit
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit < 1 || limit > 100 {
			err := merr.New(merr.ErrBadRequest, "invalid limit (must be between 1 and 100)", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Limit = limit
	}

	// Parse offset
	if offsetStr := c.Query("offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil || offset < 0 {
			err := merr.New(merr.ErrBadRequest, "invalid offset (must be >= 0)", err)
			_ = c.Error(err)
			return
		}
		usecaseReq.Offset = offset
	}

	// Parse order
	if orderStr := c.Query("order"); orderStr != "" {
		if orderStr != "created_at" && orderStr != "updated_at" {
			err := merr.New(merr.ErrBadRequest, "invalid order field (allowed: created_at, updated_at)", nil)
			_ = c.Error(err)
			return
		}
		usecaseReq.Order = orderStr
	}

	result, err := h.userMgmt.ListUsers(ctx, usecaseReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response := toListUsersResponse(result)
	c.JSON(http.StatusOK, response)
}

